package sequence

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMysqlSequence_Next(t *testing.T) {
	// 初始化
	dsn := "root:@tcp(127.0.0.1:3306)/tiny_url"
	seq := NewMysqlSequence(dsn)
	// 测试
	id, _ := seq.Next()
	// 断言
	assert.Equal(t, 6, int(id))
}
