package initialize

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/config"
	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"gorm.io/gorm"
)

var errOracleDriverMissing = errors.New("当前构建未包含 Oracle 驱动，请使用 oracle 构建标签与 Instant Client")

// Gorm 打开主库，确认连接可用后注册回调并发布句柄。
func Gorm() error {
	cfg := global.Config
	if err := cfg.ValidateConnections(); err != nil {
		return err
	}
	id := cfg.System.MainDatabase
	c := cfg.DataConnection.Connections[id]
	db, err := openConnection(c)
	if err == nil {
		err = initializeConnection(db, c)
	}
	if err != nil {
		if db != nil {
			if sqlDB, dbErr := db.DB(); dbErr == nil {
				_ = sqlDB.Close()
			}
		}
		if errors.Is(err, errOracleDriverMissing) {
			return fmt.Errorf("连接 %s (%s): %w", id, c.DbType, err)
		}
		// 驱动错误可能包含完整 DSN，启动错误只报告连接身份和错误类型。
		return fmt.Errorf("连接 %s (%s) 初始化失败 (%T)，请检查目标、凭据与网络", id, c.DbType, err)
	}
	RegisterAuditFiller(db)
	RegisterSoftDeleteFilter(db)
	RegisterDataScopeFilter(db)
	RegisterCacheInvalidator(db)
	global.Db = db
	return nil
}

func initializeConnection(db *gorm.DB, c config.Connection) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return sqlDB.PingContext(ctx)
}

func openConnection(c config.Connection) (*gorm.DB, error) {
	switch c.DbType {
	case "sqlite":
		return GormSqlite(c.GeneralDB)
	case "mysql":
		return GormMysql(c.GeneralDB)
	case "mssql":
		return GormMssql(c.GeneralDB)
	case "pgsql":
		return GormPgSql(c.GeneralDB)
	case "oracle":
		return GormOracle(c.GeneralDB)
	default:
		return nil, fmt.Errorf("不支持的数据库类型 %q", c.DbType)
	}
}

// CloseDatabase 在后台消费者退出后关闭主库连接。
func CloseDatabase() error {
	db := global.Db
	if db == nil {
		return nil
	}
	global.Db = nil
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
