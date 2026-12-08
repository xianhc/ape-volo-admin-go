package initialize

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/xianhc/ape-volo-admin-go/internal/global"
	menumodule "github.com/xianhc/ape-volo-admin-go/internal/modules/identity/menu"
	rolemodule "github.com/xianhc/ape-volo-admin-go/internal/modules/identity/role"
	usermodule "github.com/xianhc/ape-volo-admin-go/internal/modules/identity/user"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/exceptionlog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/operatelog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/scheduledjoblog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/message/emailaccount"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/message/emailtemplate"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/message/queuedemail"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/organization/department"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/organization/position"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/system/appsecret"
	dictmodule "github.com/xianhc/ape-volo-admin-go/internal/modules/system/dict"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/system/filerecord"
	jobmodule "github.com/xianhc/ape-volo-admin-go/internal/modules/system/job"
	settingmodule "github.com/xianhc/ape-volo-admin-go/internal/modules/system/setting"
	"gorm.io/gorm"
)

// InitTable 初始化数据表
func InitTable() error {
	db := global.Db
	err := db.AutoMigrate(
		// 组织模块
		department.Department{},
		position.Position{},
		position.UserPosition{},

		// 身份模块
		menumodule.Menu{},
		rolemodule.Role{},
		rolemodule.RoleDepartment{},
		menumodule.RoleMenu{},
		usermodule.User{},
		usermodule.UserRole{},

		// system模块
		appsecret.AppSecret{},
		dictmodule.Dict{},
		dictmodule.DictDetail{},
		filerecord.FileRecord{},
		settingmodule.Setting{},
		jobmodule.Job{},

		// 消息模块
		emailaccount.Account{},
		emailtemplate.MessageTemplate{},

		//队列
		queuedemail.QueuedEmail{},

		// 日志模块
		operatelog.OperateLog{},
		exceptionlog.ExceptionLog{},
		scheduledjoblog.ScheduledJobLog{},
	)
	if err != nil {
		global.Logger.Error("初始化数据库表失败")
		return err
	}
	return initLogIndexes(db)
}

// InitTableData 按依赖顺序填充空的种子表。
func InitTableData() error {
	db := global.Db
	loaders := []func(*gorm.DB) error{
		seedIfEmpty[usermodule.User],
		seedIfEmpty[rolemodule.Role],
		seedIfEmpty[menumodule.Menu],
		seedIfEmpty[department.Department],
		seedIfEmpty[position.Position],
		seedIfEmpty[settingmodule.Setting],
		seedIfEmpty[dictmodule.Dict],
		seedIfEmpty[dictmodule.DictDetail],
		seedIfEmpty[usermodule.UserRole],
		seedIfEmpty[position.UserPosition],
		seedIfEmpty[menumodule.RoleMenu],
		seedIfEmpty[emailaccount.Account],
		seedIfEmpty[emailtemplate.MessageTemplate],
		seedIfEmpty[jobmodule.Job],
	}
	for _, load := range loaders {
		if err := load(db); err != nil {
			return err
		}
	}
	return nil
}

func seedIfEmpty[T interface{ TableName() string }](db *gorm.DB) error {
	var row T
	table := row.TableName()
	if err := db.First(&row).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("检查种子表 %s 失败: %w", table, err)
	}

	seedPath := filepath.Join("resource", "db", table+".json")
	data, err := os.ReadFile(seedPath)
	if err != nil {
		return fmt.Errorf("读取 %s 的种子文件失败: %w", table, err)
	}
	var rows []T
	if err := unmarshalSeed(data, &rows); err != nil {
		return fmt.Errorf("解析 %s 的种子文件失败: %w", table, err)
	}
	if err := db.Create(rows).Error; err != nil {
		return fmt.Errorf("写入 %s 的种子数据失败: %w", table, err)
	}
	return nil
}

// seedKeyRenames 将种子字段名映射到实体 JSON 字段名。
var seedKeyRenames = map[string]string{
	"cache":    "keepAlive", // 菜单的缓存标记
	"isactive": "enabled",   // 邮件模板的启用状态
}

// unmarshalSeed 读取种子 JSON，将数字主键转换为实体标签要求的字符串。
// 布尔字段使用 true 或 false。
func unmarshalSeed(fileData []byte, target interface{}) error {
	fileData = bytes.TrimPrefix(fileData, []byte("\xef\xbb\xbf"))

	var records []map[string]json.RawMessage
	if err := json.Unmarshal(fileData, &records); err != nil {
		return err
	}

	stringKeys := seedStringFields(reflect.TypeOf(target).Elem().Elem())
	for i, record := range records {
		normalized := make(map[string]json.RawMessage, len(record))
		for key, value := range record {
			name := strings.ToLower(key)
			if renamed, ok := seedKeyRenames[name]; ok {
				key = renamed
				name = strings.ToLower(renamed)
			}
			trimmed := bytes.TrimSpace(value)
			if stringKeys[name] && len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) && trimmed[0] != '"' {
				value = json.RawMessage(`"` + string(trimmed) + `"`)
			}
			normalized[key] = value
		}
		records[i] = normalized
	}

	normalized, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, target)
}

// seedStringFields 收集结构体（含匿名内嵌）中声明为 `,string` 的 json 字段名。
func seedStringFields(t reflect.Type) map[string]bool {
	stringKeys := make(map[string]bool)

	var walk func(reflect.Type)
	walk = func(rt reflect.Type) {
		if rt.Kind() == reflect.Ptr {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct {
			return
		}
		for i := 0; i < rt.NumField(); i++ {
			field := rt.Field(i)
			if field.Anonymous {
				walk(field.Type)
				continue
			}
			tag := field.Tag.Get("json")
			if tag == "" || tag == "-" {
				continue
			}
			parts := strings.Split(tag, ",")
			if parts[0] == "" {
				continue
			}
			name := strings.ToLower(parts[0])
			for _, option := range parts[1:] {
				if option == "string" {
					stringKeys[name] = true
				}
			}
		}
	}
	walk(t)
	return stringKeys
}
