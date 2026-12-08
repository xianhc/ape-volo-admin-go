// Package logrepo 提供三类数据库日志共用的仓储操作。
package logrepo

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"github.com/xianhc/ape-volo-admin-go/internal/model"
	"github.com/xianhc/ape-volo-admin-go/internal/utils"
	"github.com/xianhc/ape-volo-admin-go/internal/utils/logqueue"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// CreateBatch 将消费者批次写入实体对应的表，并报告提交结果。
func CreateBatch[T any](ctx context.Context, entries []T) logqueue.Result {
	if ctx.Err() != nil {
		return logqueue.Result{Remaining: len(entries)}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(global.Config.LogQueue.WriteTimeoutSeconds)*time.Second)
	defer cancel()

	db := utils.FromContext(ctx)
	stmt := &gorm.Statement{DB: db}
	err := stmt.Parse(new(T))
	var insertCompleted bool
	if err == nil {
		// 限制每条 INSERT 的参数数量，同时遵守连接上的批次配置。
		size := max(1, 900/len(stmt.Schema.DBNames))
		if db.CreateBatchSize > 0 {
			size = min(size, db.CreateBatchSize)
		}
		err = utils.InTransaction(ctx, func(txCtx context.Context) error {
			// 驱动错误可能包含日志正文，批量写入只输出脱敏摘要。
			tx := utils.FromContext(txCtx).Session(&gorm.Session{Logger: logger.Discard})
			err := tx.CreateInBatches(&entries, size).Error
			insertCompleted = err == nil
			return err
		})
	}
	if err == nil {
		return logqueue.Result{Persisted: len(entries)}
	}
	global.Logger.Error("日志批量写入失败", zap.String("table", stmt.Table), zap.Int("count", len(entries)), zap.String("error_type", fmt.Sprintf("%T", err)), zap.Bool("commit_unknown", insertCompleted))
	if insertCompleted {
		return logqueue.Result{Unknown: len(entries)}
	}
	return logqueue.Result{Failed: len(entries)}
}

// Page 对已应用筛选条件的查询计数，并按稳定顺序返回指定页。
func Page[T any](db *gorm.DB, sorting string, limit, offset int) ([]T, int64, error) {
	if limit < 1 || limit > 100000 || offset < 0 {
		return nil, 0, errors.New("日志分页范围无效")
	}
	if strings.TrimSpace(sorting) == "" {
		sorting = "creation_time desc, id desc"
	}
	db = utils.ApplySorting(db, sorting)
	if db.Error != nil {
		return nil, 0, db.Error
	}

	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(new(T)); err != nil {
		return nil, 0, err
	}
	order, ok := db.Statement.Clauses["ORDER BY"].Expression.(clause.OrderBy)
	if !ok {
		return nil, 0, errors.New("无法确定日志排序")
	}
	hasID := false
	for _, column := range order.Columns {
		field := stmt.Schema.FieldsByDBName[column.Column.Name]
		if field.FieldType == reflect.TypeFor[model.CustomFieldText]() {
			return nil, 0, errors.New("日志排序不允许大文本字段")
		}
		hasID = hasID || field.DBName == "id"
	}
	if !hasID {
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true})
	}

	items := make([]T, 0)
	var total int64
	if err := db.Count(&total).Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// FilterCreationTime 将可选的闭区间应用到日志查询。
func FilterCreationTime(db *gorm.DB, bounds []time.Time) *gorm.DB {
	switch {
	case len(bounds) == 0:
		return db
	case len(bounds) != 2:
		_ = db.AddError(errors.New("创建时间必须包含起止两个值"))
		return db
	case bounds[0].After(bounds[1]):
		_ = db.AddError(errors.New("创建时间起止顺序无效"))
		return db
	}
	col := clause.Column{Name: "creation_time"}
	return db.Where(clause.Gte{Column: col, Value: bounds[0].Local()}, clause.Lte{Column: col, Value: bounds[1].Local()})
}
