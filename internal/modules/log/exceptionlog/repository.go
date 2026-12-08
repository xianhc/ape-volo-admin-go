package exceptionlog

import (
	"context"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/internal/logrepo"
	"github.com/xianhc/ape-volo-admin-go/internal/utils"
	"github.com/xianhc/ape-volo-admin-go/internal/utils/logqueue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// queryOptions 描述异常日志列表查询的数据库参数。
//
// Service 负责从 HTTP 请求转换该结构。
type queryOptions struct {
	KeyWords      string
	CreateTime    []time.Time
	Sorting       string
	Limit, Offset int
}

// repository 封装异常日志的数据库访问。
type repository struct{}

// CreateBatch 将消费者批次写入主库。
func (repository) CreateBatch(ctx context.Context, entries []ExceptionLog) logqueue.Result {
	return logrepo.CreateBatch(ctx, entries)
}

// List 查询一页异常日志及分页前总数。
//
// 查询支持描述关键字和创建时间范围。
func (repository) List(ctx context.Context, options queryOptions) ([]ExceptionLog, int64, error) {
	db := buildQuery(utils.FromContext(ctx).Model(&ExceptionLog{}), options)
	return logrepo.Page[ExceptionLog](db, options.Sorting, options.Limit, options.Offset)
}

func buildQuery(db *gorm.DB, options queryOptions) *gorm.DB {
	if options.KeyWords != "" {
		db = db.Where(clause.Like{Column: clause.Column{Name: "description"}, Value: "%" + options.KeyWords + "%"})
	}
	return logrepo.FilterCreationTime(db, options.CreateTime)
}
