package sequence

import (
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const (
	sqlReplaceIntoStub = `
		replace into sequence (stub) values ('a');
	`
)

type MysqlSequence struct {
	conn sqlx.SqlConn
}

func NewMysqlSequence(dsn string) *MysqlSequence {
	return &MysqlSequence{
		conn: sqlx.NewMysql(dsn),
	}
}

// 取号
func (m *MysqlSequence) Next() (seq uint, err error) {
	//预编译
	var stmt sqlx.StmtSession
	stmt, err = m.conn.Prepare(sqlReplaceIntoStub)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	//执行
	ret, err := stmt.Exec()
	if err != nil {
		logx.Error("Exec err:", err)
		return 0, err
	}
	//获取自增ID
	lid, err := ret.LastInsertId()
	if err != nil {
		logx.Error("LastInsertId err:", err)
		return 0, err
	}
	return uint(lid), nil
}
