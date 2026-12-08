package initialize

import (
	"fmt"
	"strings"

	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/exceptionlog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/operatelog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/scheduledjoblog"
	"gorm.io/gorm"
)

// initLogIndexes 为主库日志表补齐分页和常用筛选索引。
func initLogIndexes(db *gorm.DB) error {
	indexes := []struct {
		model   interface{ TableName() string }
		name    string
		columns []string
	}{
		{operatelog.OperateLog{}, "idx_log_operate_time", []string{"creation_time", "id"}},
		{operatelog.OperateLog{}, "idx_log_operate_creator_time", []string{"creator_id", "creation_time", "id"}},
		{exceptionlog.ExceptionLog{}, "idx_log_exception_time", []string{"creation_time", "id"}},
		{scheduledjoblog.ScheduledJobLog{}, "idx_log_job_time", []string{"creation_time", "id"}},
		{scheduledjoblog.ScheduledJobLog{}, "idx_log_job_group_time", []string{"job_group", "creation_time", "id"}},
		{scheduledjoblog.ScheduledJobLog{}, "idx_log_job_success_time", []string{"is_success", "creation_time", "id"}},
	}
	stmt := &gorm.Statement{DB: db}
	for _, index := range indexes {
		if db.Migrator().HasIndex(index.model, index.name) {
			continue
		}
		columns := make([]string, len(index.columns))
		for i, column := range index.columns {
			columns[i] = stmt.Quote(column)
		}
		table := stmt.Quote(index.model.TableName())
		sql := "CREATE INDEX " + stmt.Quote(index.name) + " ON " + table + " (" + strings.Join(columns, ", ") + ")"
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("创建日志索引 %s: %w", index.name, err)
		}
	}
	return nil
}
