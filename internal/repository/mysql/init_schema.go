package mysql

import (
	"gin_scaffold/internal/database"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// InitSchemaWithTempDB 使用临时数据库连接初始化表结构
// 用于在数据库不存在时创建数据库和表
func InitSchemaWithTempDB(tempDB *sqlx.DB, schemaFilePath string) error {
	// 读取 schema.sql 文件
	content, err := ioutil.ReadFile(schemaFilePath)
	if err != nil {
		zap.L().Error("读取 schema 文件失败", zap.Error(err), zap.String("path", schemaFilePath))
		return err
	}

	// 直接执行整个 SQL 文件内容（利用 multiStatements=true）
	sqlContent := string(content)

	zap.L().Debug("开始执行 schema.sql")
	_, err = tempDB.Exec(sqlContent)
	if err != nil {
		zap.L().Error("执行 schema 文件失败", zap.Error(err))
		return err
	}

	zap.L().Info("数据库表结构初始化成功")
	return nil
}

// InitSchemaWithTempDBFromProjectRoot 使用临时连接从项目根目录初始化数据库表结构
func InitSchemaWithTempDBFromProjectRoot(tempDB *sqlx.DB) error {
	schemaPath := filepath.Join("configs", "schema.sql")
	return InitSchemaWithTempDB(tempDB, schemaPath)
}

// InitSchema 初始化数据库表结构
// 从 schema.sql 文件读取并执行建表语句
func InitSchema(schemaFilePath string) error {
	// 读取 schema.sql 文件
	content, err := ioutil.ReadFile(schemaFilePath)
	if err != nil {
		zap.L().Error("读取 schema 文件失败", zap.Error(err), zap.String("path", schemaFilePath))
		return err
	}

	// 执行 SQL 语句
	if err := executeSQLFile(string(content)); err != nil {
		zap.L().Error("执行 schema 文件失败", zap.Error(err))
		return err
	}

	zap.L().Info("数据库表结构初始化成功")
	return nil
}

// InitSchemaFromProjectRoot 从项目根目录初始化数据库表结构
// 自动定位 configs/schema.sql 文件
func InitSchemaFromProjectRoot() error {
	schemaPath := filepath.Join("configs", "schema.sql")
	return InitSchema(schemaPath)
}

// executeSQLFile 执行 SQL 文件内容
// 支持多语句执行，以分号分隔
func executeSQLFile(sqlContent string) error {
	return executeSQLFileWithDB(database.GetDB(), sqlContent)
}

// executeSQLFileWithDB 使用指定的数据库连接执行 SQL 文件内容
// 支持多语句执行，以分号分隔
func executeSQLFileWithDB(database *sqlx.DB, sqlContent string) error {
	// 分割 SQL 语句（按分号分隔）
	statements := strings.Split(sqlContent, ";")

	for _, stmt := range statements {
		// 去除空白和注释
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}

		// 跳过 SET 语句
		if strings.HasPrefix(strings.ToUpper(stmt), "SET") {
			_, err := database.Exec(stmt)
			if err != nil {
				zap.L().Warn("执行 SET 语句失败", zap.Error(err), zap.String("statement", stmt))
				// SET 语句失败不影响后续执行
				continue
			}
			continue
		}

		// 执行其他 SQL 语句
		if stmt != "" {
			_, err := database.Exec(stmt)
			if err != nil {
				zap.L().Error("执行 SQL 语句失败",
					zap.Error(err),
					zap.String("statement", stmt[:min(len(stmt), 100)]+"..."))
				return err
			}
		}
	}

	return nil
}

// CheckTableExists 检查表是否存在
func CheckTableExists(tableName string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM information_schema.tables
	          WHERE table_schema = DATABASE() AND table_name = ?`

	err := database.GetDB().Get(&count, query, tableName)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// DropAllTables 删除所有表（危险操作，仅用于开发环境）
func DropAllTables() error {
	tables := []string{
		"call_score",
		"system_config",
		"aggregation_result",
		"task",
		"nlp_result",
		"asr_result",
		"call_record",
		"sop_question",
		"sop_section",
		"sop_template",
		"scoring_dimension",
		"scene",
		"customer",
	}

	for _, table := range tables {
		_, err := database.GetDB().Exec("DROP TABLE IF EXISTS " + table)
		if err != nil {
			zap.L().Error("删除表失败", zap.Error(err), zap.String("table", table))
			return err
		}
		zap.L().Info("删除表成功", zap.String("table", table))
	}

	return nil
}

// InitData 初始化基础数据
// 从 init_data.sql 文件读取并执行数据插入语句
func InitData(dataFilePath string) error {
	// 读取 init_data.sql 文件
	content, err := ioutil.ReadFile(dataFilePath)
	if err != nil {
		zap.L().Error("读取初始数据文件失败", zap.Error(err), zap.String("path", dataFilePath))
		return err
	}

	// 执行 SQL 语句
	if err := executeSQLFile(string(content)); err != nil {
		zap.L().Error("执行初始数据文件失败", zap.Error(err))
		return err
	}

	zap.L().Info("初始数据插入成功")
	return nil
}

// InitDataFromProjectRoot 从项目根目录初始化基础数据
// 自动定位 configs/init_data.sql 文件
func InitDataFromProjectRoot() error {
	dataPath := filepath.Join("configs", "init_data.sql")
	return InitData(dataPath)
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
