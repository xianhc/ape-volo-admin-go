package scheduledjoblog

import (
	"context"

	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/internal/logrepo"
	"github.com/xianhc/ape-volo-admin-go/internal/utils"
	"github.com/xianhc/ape-volo-admin-go/internal/utils/logqueue"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// queryOptions 描述调度任务日志列表查询的数据库参数。
//
// Service 负责从 HTTP 请求转换该结构。
type queryOptions struct {
	JobName, JobGroup string
	IsSuccess         *bool
	Sorting           string
	Limit, Offset     int
}

// repository 封装调度任务日志的数据库访问。
type repository struct{}

// CreateBatch 将消费者批次写入主库。
func (repository) CreateBatch(ctx context.Context, entries []ScheduledJobLog) logqueue.Result {
	return logrepo.CreateBatch(ctx, entries)
}

// List 查询一页任务执行日志及分页前总数。
//
// 未指定排序时默认按创建时间倒序。
func (repository) List(ctx context.Context, options queryOptions) ([]ScheduledJobLog, int64, error) {
	db := buildQuery(utils.FromContext(ctx).Model(&ScheduledJobLog{}), options)
	return logrepo.Page[ScheduledJobLog](db, options.Sorting, options.Limit, options.Offset)
}

func buildQuery(db *gorm.DB, options queryOptions) *gorm.DB {
	if options.JobName != "" {
		db = db.Where(clause.Like{Column: clause.Column{Name: "job_name"}, Value: "%" + options.JobName + "%"})
	}
	if options.JobGroup != "" {
		db = db.Where(clause.Eq{Column: clause.Column{Name: "job_group"}, Value: options.JobGroup})
	}
	if options.IsSuccess != nil {
		db = db.Where(clause.Eq{Column: clause.Column{Name: "is_success"}, Value: *options.IsSuccess})
	}
	return db
}
