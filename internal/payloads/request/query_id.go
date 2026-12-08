package request

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xianhc/ape-volo-admin-go/internal/payloads/response"
)

// BindQueryID 读取必填的十进制 int64 查询参数 id，失败时写入 HTTP 400 响应。
func BindQueryID(c *gin.Context) (int64, bool) {
	raw := c.Query("id")
	if raw == "" {
		response.Error("id is null", nil, c)
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		message := "id 必须是十进制整数"
		if errors.Is(err, strconv.ErrRange) {
			message = "id 超出 int64 范围"
		}
		response.Error(message, nil, c)
		return 0, false
	}
	return id, true
}
