package utils

import (
	"context"

	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// LogDatabaseError 记录数据库错误所在的模块和操作，并返回原错误。
func LogDatabaseError(module, operation string, err error) error {
	global.Logger.Error("db error", zap.String("module", module), zap.String("operation", operation), zap.Error(err))
	return err
}

// FromContext 返回绑定了请求上下文的数据库句柄。
//
// 为什么不用 global.Db：
//   - 客户端断开或超时后，绑定了 context 的 SQL 会被中断，不会白跑；
//   - ORM 写回调能通过 Statement.Context 读到操作人，审计字段不必在入口手工写；
//   - 请求处于事务中时直接复用该事务，多个 service 的写入落在同一事务里。
//
// ctx 为 nil 时退化为 global.Db，避免调用方漏传导致 panic。
func FromContext(ctx context.Context) *gorm.DB {
	if ctx == nil {
		return global.Db
	}
	if !TxSkipped(ctx) {
		if tx, ok := TxFromContext(ctx).(*gorm.DB); ok && tx != nil {
			return tx.Session(&gorm.Session{NewDB: true, Context: ctx})
		}
	}
	return global.Db.WithContext(ctx)
}
