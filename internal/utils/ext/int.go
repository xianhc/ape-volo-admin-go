package ext

import (
	"strconv"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"go.uber.org/zap"
)

func StringToInt(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		global.Logger.Error(err.Error(), zap.Error(err))
		return 0
	}
	return val
}

func GetTimestamp(date time.Time) (timestamp int64) {
	return date.UnixNano() / int64(time.Millisecond)
}
