package main

import (
	"strings"
	"testing"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

// 用 DryRun 模式验证 SQL Server 方言生成的 T-SQL，不依赖真实 SQL Server 实例。
func dryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(
		sqlserver.Open("sqlserver://sa:Passw0rd@localhost:1433?database=godemo&encrypt=disable"),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestSQLServerDialectAndZeroValueUpdate(t *testing.T) {
	db := dryRunDB(t)
	if db.Dialector.Name() != "sqlserver" {
		t.Fatalf("期望 sqlserver 驱动, 得到 %s", db.Dialector.Name())
	}

	// 带 Select 时 false 零值会被写入 [done]
	withSelect := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(&Todo{}).Where("id = ?", 7).Select("done").Update("done", false)
	})
	if !strings.Contains(withSelect, `"done"=0`) || !strings.Contains(withSelect, `UPDATE "todos"`) {
		t.Fatalf("期望写入 false 零值, 实际 SQL: %s", withSelect)
	}

	// 不带 Select 的 struct 更新会跳过 false 零值，即"零值更新陷阱"
	trap := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(&Todo{}).Where("id = ?", 7).Updates(Todo{Done: false})
	})
	if strings.Contains(strings.ToLower(trap), `"done"`) {
		t.Fatalf("预期 GORM 跳过 false 零值, 实际 SQL: %s", trap)
	}
}
