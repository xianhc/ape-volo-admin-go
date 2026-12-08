package operatelog

import (
	"context"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/internal/logrepo"
	"github.com/xianhc/ape-volo-admin-go/internal/utils"
	"github.com/xianhc/ape-volo-admin-go/internal/utils/logqueue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// queryOptions 描述操作日志列表查询的数据库参数。
//
// CreatorId 非 nil 时只查询指定用户创建的日志。
type queryOptions struct {
	KeyWords   string
	CreateTime []time.Time
	CreatorId  *int64
	Sorting    string
	Limit      int
	Offset     int
}

// repository 封装操作日志的数据库访问。
type repository struct{}

// CreateBatch 将消费者批次写入主库。
func (repository) CreateBatch(ctx context.Context, entries []OperateLog) logqueue.Result {
	return logrepo.CreateBatch(ctx, entries)
}

// List 查询一页操作日志及分页前总数。
//
// 查询支持描述关键字、创建时间和创建者筛选。
func (repository) List(ctx context.Context, options queryOptions) ([]OperateLog, int64, error) {
	db := buildQuery(utils.FromContext(ctx).Model(&OperateLog{}), options)
	return logrepo.Page[OperateLog](db, options.Sorting, options.Limit, options.Offset)
}

// CountByDay 按本地日历日统计操作日志，按日期顺序返回，缺失日期为零。
func (repository) CountByDay(ctx context.Context, start time.Time, days int) ([]int, error) {
	db := utils.FromContext(ctx).Model(&OperateLog{}).Session(&gorm.Session{})
	counts := make([]int, days)
	col := clause.Column{Name: "creation_time"}
	for index := range counts {
		end := start.AddDate(0, 0, 1)
		var count int64
		if err := db.Where(clause.Gte{Column: col, Value: start}, clause.Lt{Column: col, Value: end}).Count(&count).Error; err != nil {
			return nil, err
		}
		counts[index] = int(count)
		start = end
	}
	return counts, nil
}

func buildQuery(db *gorm.DB, options queryOptions) *gorm.DB {
	if options.KeyWords != "" {
		db = db.Where(clause.Like{Column: clause.Column{Name: "description"}, Value: "%" + options.KeyWords + "%"})
	}
	db = logrepo.FilterCreationTime(db, options.CreateTime)
	if options.CreatorId != nil {
		db = db.Where(clause.Eq{Column: clause.Column{Name: "creator_id"}, Value: *options.CreatorId})
	}
	return db
}
