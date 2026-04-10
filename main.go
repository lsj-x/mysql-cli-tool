package main

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

var (
	db           *sql.DB
	currentDB    string
	currentTable string
	columns      []ColumnInfo
	pkColumn     string // 主键列名，默认 "id"
)

type ColumnInfo struct {
	Name     string
	Type     string
	Nullable bool
	IsPK     bool
}

// 启动参数配置
type Config struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
	InitTable  string // 启动时指定的初始表
	AutoTable  bool   // 是否自动选择第一个表
	ShowHelp   bool
}

func parseArgs() Config {
	config := Config{
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "models"),
		AutoTable:  false,
		ShowHelp:   false,
	}

	// 定义命令行参数
	flag.StringVar(&config.DBUser, "user", config.DBUser, "数据库用户名")
	flag.StringVar(&config.DBUser, "u", config.DBUser, "数据库用户名 (简写)")
	
	flag.StringVar(&config.DBPassword, "password", config.DBPassword, "数据库密码")
	flag.StringVar(&config.DBPassword, "p", config.DBPassword, "数据库密码 (简写)")
	
	flag.StringVar(&config.DBHost, "host", config.DBHost, "数据库主机")
	flag.StringVar(&config.DBPort, "port", config.DBPort, "数据库端口")
	
	flag.StringVar(&config.DBName, "database", config.DBName, "数据库名称")
	flag.StringVar(&config.DBName, "d", config.DBName, "数据库名称 (简写)")
	
	flag.StringVar(&config.InitTable, "table", config.InitTable, "启动时指定的初始表名")
	flag.StringVar(&config.InitTable, "t", config.InitTable, "启动时指定的初始表名 (简写)")
	
	flag.BoolVar(&config.AutoTable, "auto-table", config.AutoTable, "自动选择第一个表，不提示")
	flag.BoolVar(&config.AutoTable, "a", config.AutoTable, "自动选择第一个表 (简写)")
	
	flag.BoolVar(&config.ShowHelp, "help", config.ShowHelp, "显示帮助信息")
	flag.BoolVar(&config.ShowHelp, "h", config.ShowHelp, "显示帮助信息 (简写)")

	flag.Usage = func() {
		fmt.Println(`
🐬 MySQL CLI Tool - 万能数据库管理工具

用法:
  mysql-cli [选项]

选项:
  -u, -user <用户名>       数据库用户名 (默认：root, 或 DB_USER 环境变量)
  -p, -password <密码>     数据库密码 (默认：空，或 DB_PASSWORD 环境变量)
  -host <主机>             数据库主机 (默认：localhost, 或 DB_HOST 环境变量)
  -port <端口>             数据库端口 (默认：3306, 或 DB_PORT 环境变量)
  -d, -database <库名>     数据库名称 (默认：models, 或 DB_NAME 环境变量)
  -t, -table <表名>        启动时直接切换到指定表
  -a, -auto-table         自动选择第一个表，不交互提示
  -h, -help               显示此帮助信息

示例:
  mysql-cli                              # 使用默认配置启动
  mysql-cli -u root -p secret -d test   # 指定用户名、密码和数据库
  mysql-cli --host 192.168.1.100        # 指定远程主机
  mysql-cli -a                          # 自动选择第一个表
  mysql-cli -t users                      # 直接切换到 users 表
  mysql-cli -d test -t products -a      # 组合使用：指定库和表

环境变量:
  DB_USER, DB_PASSWORD, DB_HOST, DB_PORT, DB_NAME
  可以通过环境变量配置，命令行参数优先于环境变量

交互命令:
  启动后输入 'help' 查看所有可用命令
`)
	}

	flag.Parse()

	if config.ShowHelp {
		flag.Usage()
		os.Exit(0)
	}

	return config
}

func main() {
	// 解析命令行参数
	config := parseArgs()

	// 构建 DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
		config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ 数据库连接失败：%v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ 数据库连接失败：%v\n", err)
		os.Exit(1)
	}

	currentDB = config.DBName
	fmt.Printf("🎉 成功连接到数据库 %s@%s:%s\n", currentDB, config.DBHost, config.DBPort)
	fmt.Println("输入 'help' 查看命令，输入 'exit' 退出")

	// 选择初始表
	if config.InitTable != "" {
		// 用户指定了表名，直接切换
		currentTable = config.InitTable
		columns, pkColumn, err = getTableColumns(currentTable)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 表 '%s' 不存在或无法访问：%v\n", currentTable, err)
			os.Exit(1)
		}
		fmt.Printf("✅ 已切换到表：%s (主键：%s)\n", currentTable, pkColumn)
	} else if config.AutoTable {
		// 自动选择第一个表
		tables, err := getTableList()
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 获取表列表失败：%v\n", err)
			os.Exit(1)
		}
		if len(tables) == 0 {
			fmt.Fprintf(os.Stderr, "❌ 数据库中没有表\n")
			os.Exit(1)
		}
		currentTable = tables[0]
		columns, pkColumn, err = getTableColumns(currentTable)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 获取表结构失败：%v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ 自动选择表：%s (主键：%s)\n", currentTable, pkColumn)
	} else {
		// 交互式选择表
		if err := selectTable(); err != nil {
			fmt.Fprintf(os.Stderr, "❌ 选择表失败：%v\n", err)
			os.Exit(1)
		}
	}

	runInteractiveShell()
}

func runInteractiveShell() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("%s.%s> ", currentDB, currentTable)
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			fmt.Println("👋 再见！")
			break
		}
		handleCommand(line, scanner)
	}
}

func handleCommand(line string, scanner *bufio.Scanner) {
	parts := parseCommandLine(line)
	if len(parts) == 0 {
		return
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	switch cmd {
	case "help":
		showHelp()
	case "tables", "switch":
		selectTable()
	case "desc", "describe":
		showTableStructure()
	case "list":
		handleList(args)
	case "search":
		handleSearch(args)
	case "get":
		handleGet(args)
	case "add":
		handleAdd(scanner)
	case "update":
		handleUpdate(scanner)
	case "batch-update":
		handleBatchUpdate(scanner)
	case "delete":
		handleDelete(args, scanner)
	case "batch-delete":
		handleBatchDelete(args, scanner)
	case "export":
		handleExport(args)
	case "import":
		handleImport(args, scanner)
	default:
		fmt.Printf("❌ 未知命令：%s，输入 'help' 查看帮助\n", cmd)
	}
}

func showHelp() {
	fmt.Println(`
 可用命令:
   tables / switch    列出所有表并切换当前操作表
   desc               显示当前表结构
   list [选项]        列出当前表记录
       --page, -p <页码>     指定页码 (默认：1)
       --limit, -l <条数>    每页条数 (默认：100)
       --all, -a             显示全部记录 (>1000 条需确认)
   search <列名> <关键字>   模糊查询（LIKE '%关键字%'）
   get <id>                根据主键查看单条记录详情
   add                     向导式新增记录
   update                  向导式修改单条记录
   batch-update            批量修改记录
   delete <id>             根据主键删除单条记录（需确认）
   batch-delete <id1,id2..> 批量删除记录（需确认）
   export [选项]           导出数据
       --format, -f csv|json  导出格式 (默认：csv)
       --file, -o <文件名>    输出文件名 (默认：table_name.csv/json)
       --all                  导出全部记录
   import <文件> [选项]      导入数据
       --format, -f csv|json  导入格式 (默认：自动检测)
       --dry-run              预览导入，不实际写入
   exit / quit             退出程序
   help                    显示此帮助信息`)
}

// ---------- 表选择与结构获取 ----------
func getTableList() ([]string, error) {
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = ?", currentDB)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, nil
}

func selectTable() error {
	tables, err := getTableList()
	if err != nil {
		return err
	}
	if len(tables) == 0 {
		return fmt.Errorf("数据库中没有表")
	}

	fmt.Println("\n📋 数据库中的表：")
	for i, t := range tables {
		fmt.Printf(" %d. %s\n", i+1, t)
	}

	fmt.Print("请输入序号选择表 (输入 'q' 退出): ")
	var input string
	fmt.Scanln(&input)
	
	if strings.ToLower(input) == "q" || strings.ToLower(input) == "quit" {
		fmt.Println("👋 退出程序")
		os.Exit(0)
	}
	
	idx, err := strconv.Atoi(input)
	if err != nil || idx < 1 || idx > len(tables) {
		return fmt.Errorf("无效选择")
	}

	currentTable = tables[idx-1]
	// 获取表结构并推断主键
	columns, pkColumn, err = getTableColumns(currentTable)
	if err != nil {
		return err
	}

	fmt.Printf("✅ 当前表切换为：%s (主键：%s)\n", currentTable, pkColumn)
	return nil
}

func getTableColumns(tableName string) ([]ColumnInfo, string, error) {
	rows, err := db.Query(`
		SELECT column_name, data_type, is_nullable, column_key 
		FROM information_schema.columns 
		WHERE table_schema = ? AND table_name = ? 
		ORDER BY ordinal_position`,
		currentDB, tableName)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var cols []ColumnInfo
	pk := "id" // 默认假设为 id

	for rows.Next() {
		var name, dataType, isNullable, columnKey string
		if err := rows.Scan(&name, &dataType, &isNullable, &columnKey); err != nil {
			return nil, "", err
		}
		isPK := columnKey == "PRI"
		if isPK {
			pk = name
		}
		cols = append(cols, ColumnInfo{
			Name:     name,
			Type:     dataType,
			Nullable: isNullable == "YES",
			IsPK:     isPK,
		})
	}
	return cols, pk, nil
}

func showTableStructure() {
	fmt.Printf("\n表 %s 结构:\n", currentTable)
	fmt.Printf("%-20s %-20s %-10s %s\n", "列名", "类型", "可空", "主键")
	fmt.Println(strings.Repeat("-", 60))
	for _, col := range columns {
		pkFlag := ""
		if col.IsPK {
			pkFlag = "✓"
		}
		nullable := "NOT NULL"
		if col.Nullable {
			nullable = "NULL"
		}
		fmt.Printf("%-20s %-20s %-10s %s\n", col.Name, col.Type, nullable, pkFlag)
	}
}

// ---------- CRUD 操作 ----------
func handleList(args []string) {
	// 解析参数：--page, --limit, --all
	page := 1
	limit := 100
	showAll := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--page", "-p":
			if i+1 < len(args) {
				if p, err := strconv.Atoi(args[i+1]); err == nil && p > 0 {
					page = p
					i++
				}
			}
		case "--limit", "-l":
			if i+1 < len(args) {
				if l, err := strconv.Atoi(args[i+1]); err == nil && l > 0 {
					limit = l
					i++
				}
			}
		case "--all", "-a":
			showAll = true
		}
	}

	// 如果显示全部，先查询总数
	if showAll {
		var totalCount int
		if err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM `%s`", currentTable)).Scan(&totalCount); err != nil {
			fmt.Printf("❌ 查询总数失败：%v\n", err)
			return
		}
		if totalCount > 1000 {
			fmt.Printf("⚠️ 警告：记录数 (%d) 超过 1000，建议分页查看\n", totalCount)
			fmt.Print("确定显示全部吗？(y/N): ")
			var confirm string
			fmt.Scanln(&confirm)
			if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
				fmt.Println("❌ 已取消")
				return
			}
		}
		limit = totalCount
	}

	// 计算 OFFSET
	offset := (page - 1) * limit
	query := fmt.Sprintf("SELECT * FROM `%s` LIMIT %d OFFSET %d", currentTable, limit, offset)
	rows, err := db.Query(query)
	if err != nil {
		fmt.Printf("❌ 查询失败：%v\n", err)
		return
	}
	defer rows.Close()

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	// 查询总数用于分页显示
	var totalCount int
	if err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM `%s`", currentTable)).Scan(&totalCount); err != nil {
		fmt.Printf("❌ 查询总数失败：%v\n", err)
		return
	}

	totalPages := (totalCount + limit - 1) / limit
	fmt.Printf("\n表 %s 的记录 (第 %d/%d 页，共 %d 条):\n", currentTable, page, totalPages, totalCount)
	printColumnHeaders()

	count := 0
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			fmt.Printf("❌ 扫描失败：%v\n", err)
			continue
		}
		printRow(values)
		count++
	}

	fmt.Printf("共 %d 条记录 (显示 %d-%d 条)\n", totalCount, offset+1, offset+count)

	// 显示分页导航提示
	if totalPages > 1 {
		fmt.Println("\n💡 提示：使用 `list --page <页码> --limit <每页条数>` 翻页")
		fmt.Printf("     示例：list --page %d --limit %d  |  list --all\n", page+1, limit)
	}
}

func handleSearch(args []string) {
	if len(args) < 2 {
		fmt.Println("❌ 用法：search <列名> <关键字>")
		return
	}

	colName := args[0]
	keyword := args[1]

	// 验证列名
	var colExists bool
	for _, c := range columns {
		if strings.EqualFold(c.Name, colName) {
			colExists = true
			break
		}
	}
	if !colExists {
		fmt.Printf("❌ 列 '%s' 不存在\n", colName)
		return
	}

	query := fmt.Sprintf("SELECT * FROM `%s` WHERE `%s` LIKE ?", currentTable, colName)
	rows, err := db.Query(query, "%"+keyword+"%")
	if err != nil {
		fmt.Printf("❌ 查询失败：%v\n", err)
		return
	}
	defer rows.Close()

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	fmt.Printf("\n搜索结果 (列 %s 包含 '%s'):\n", colName, keyword)
	printColumnHeaders()

	count := 0
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			fmt.Printf("❌ 扫描失败：%v\n", err)
			continue
		}
		printRow(values)
		count++
	}
	fmt.Printf("共 %d 条记录\n", count)
}

func handleGet(args []string) {
	if len(args) < 1 {
		fmt.Printf("❌ 用法：get <%s>\n", pkColumn)
		return
	}

	idVal := args[0]
	query := fmt.Sprintf("SELECT * FROM `%s` WHERE `%s` = ?", currentTable, pkColumn)
	row := db.QueryRow(query, idVal)

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := row.Scan(valuePtrs...); err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("❌ 记录不存在 (%s = %s)\n", pkColumn, idVal)
		} else {
			fmt.Printf("❌ 查询失败：%v\n", err)
		}
		return
	}

	fmt.Println("\n记录详情:")
	for i, col := range columns {
		val := values[i]
		display := formatValue(val)
		fmt.Printf(" %s: %s\n", col.Name, display)
	}
}

func handleAdd(scanner *bufio.Scanner) {
	fmt.Println("\n📝 新增记录 (输入值，留空表示 NULL):")

	fieldValues := make(map[string]interface{})
	for _, col := range columns {
		if col.IsPK && strings.Contains(col.Type, "int") {
			// 自增主键跳过
			continue
		}
		fmt.Printf("%s (%s): ", col.Name, col.Type)
		input := promptUser(scanner)
		if input == "" {
			fieldValues[col.Name] = nil
		} else {
			fieldValues[col.Name] = input
		}
	}

	if len(fieldValues) == 0 {
		fmt.Println("❌ 没有可插入的列")
		return
	}

	// 构造 INSERT 语句
	var colNames []string
	var placeholders []string
	var addArgs []interface{}
	for _, col := range columns {
		if val, ok := fieldValues[col.Name]; ok {
			colNames = append(colNames, "`"+col.Name+"`")
			placeholders = append(placeholders, "?")
			addArgs = append(addArgs, val)
		}
	}

	query := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", currentTable, strings.Join(colNames, ","), strings.Join(placeholders, ","))
	result, err := db.Exec(query, addArgs...)
	if err != nil {
		fmt.Printf("❌ 插入失败：%v\n", err)
		return
	}

	id, _ := result.LastInsertId()
	fmt.Printf("✅ 插入成功，新记录 ID: %d\n", id)
}

func handleUpdate(scanner *bufio.Scanner) {
	// 先列出记录，让用户选择 ID
	fmt.Printf("\n当前表 %s 的记录 (选择要修改的记录):\n", currentTable)
	handleList([]string{})

	fmt.Printf("请输入要修改的记录的 %s 值：", pkColumn)
	idStr := promptUser(scanner)
	if idStr == "" {
		fmt.Println("❌ 输入不能为空")
		return
	}

	// 检查记录是否存在
	var count int
	checkQuery := fmt.Sprintf("SELECT COUNT(*) FROM `%s` WHERE `%s` = ?", currentTable, pkColumn)
	if err := db.QueryRow(checkQuery, idStr).Scan(&count); err != nil || count == 0 {
		fmt.Printf("❌ 记录不存在 (%s = %s)\n", pkColumn, idStr)
		return
	}

	// 读取当前记录
	query := fmt.Sprintf("SELECT * FROM `%s` WHERE `%s` = ?", currentTable, pkColumn)
	row := db.QueryRow(query, idStr)

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}
	if err := row.Scan(valuePtrs...); err != nil {
		fmt.Printf("❌ 读取记录失败：%v\n", err)
		return
	}

	// 显示记录详情
	fmt.Println("\n当前记录内容:")
	for i, col := range columns {
		display := formatValue(values[i])
		fmt.Printf(" %s (%s): %s\n", col.Name, col.Type, display)
	}

	// 选择要修改的列
	fmt.Print("\n请输入要修改的列名：")
	colName := promptUser(scanner)

	var targetCol *ColumnInfo
	var colIndex int
	for i := range columns {
		if strings.EqualFold(columns[i].Name, colName) {
			targetCol = &columns[i]
			colIndex = i
			break
		}
	}
	if targetCol == nil {
		fmt.Printf("❌ 列 '%s' 不存在\n", colName)
		return
	}

	if targetCol.IsPK {
		fmt.Println("❌ 不建议修改主键列，请使用删除 + 新增或直接执行 SQL")
		return
	}

	// 输入新值
	fmt.Printf("当前值：%s\n", formatValue(values[colIndex]))
	fmt.Print("新值 (留空设为 NULL): ")
	newVal := promptUser(scanner)

	// 确认
	fmt.Printf("\n即将更新 %s = %s (原值：%s)\n", targetCol.Name, newVal, formatValue(values[colIndex]))
	fmt.Print("确认修改？(y/N): ")
	confirm := strings.ToLower(promptUser(scanner))
	if confirm != "y" && confirm != "yes" {
		fmt.Println("❌ 已取消")
		return
	}

	// 执行更新
	var updateQuery string
	var updArgs []interface{}
	if newVal == "" {
		updateQuery = fmt.Sprintf("UPDATE `%s` SET `%s` = NULL WHERE `%s` = ?", currentTable, targetCol.Name, pkColumn)
		updArgs = []interface{}{idStr}
	} else {
		updateQuery = fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE `%s` = ?", currentTable, targetCol.Name, pkColumn)
		updArgs = []interface{}{newVal, idStr}
	}

	if _, err := db.Exec(updateQuery, updArgs...); err != nil {
		fmt.Printf("❌ 更新失败：%v\n", err)
		return
	}

	fmt.Println("✅ 更新成功")
}

func handleBatchUpdate(scanner *bufio.Scanner) {
	fmt.Println("\n🔄 批量修改记录")
	fmt.Println("格式：修改某列的值为同一个值")
	fmt.Println()

	// 1. 选择要修改的列
	fmt.Println("可用列:")
	for i, col := range columns {
		fmt.Printf(" %d. %s (%s)\n", i+1, col.Name, col.Type)
	}
	fmt.Print("请输入要修改的列名：")
	colName := promptUser(scanner)

	var targetCol *ColumnInfo
	for _, col := range columns {
		if strings.EqualFold(col.Name, colName) {
			targetCol = &col
			break
		}
	}
	if targetCol == nil {
		fmt.Printf("❌ 列 '%s' 不存在\n", colName)
		return
	}

	if targetCol.IsPK {
		fmt.Println("❌ 不建议批量修改主键列，可能导致数据混乱")
		return
	}

	// 2. 输入新值
	fmt.Print("请输入新值 (留空设为 NULL): ")
	newVal := promptUser(scanner)

	// 3. 选择要修改的记录
	fmt.Println("\n选择要修改的记录:")
	fmt.Println("  1. 输入 ID 列表 (如：1,2,3,4)")
	fmt.Println("  2. 输入条件查询 (如：status=inactive)")
	fmt.Print("请选择 (1/2): ")
	choice := promptUser(scanner)

	var ids []string
	if choice == "1" {
		fmt.Print("请输入 ID 列表 (逗号分隔): ")
		idList := promptUser(scanner)
		ids = parseIDList(idList)
	} else if choice == "2" {
		fmt.Print("请输入条件 (格式：列=值): ")
		condition := promptUser(scanner)
		// 解析条件
		parts := strings.SplitN(condition, "=", 2)
		if len(parts) != 2 {
			fmt.Println("❌ 条件格式错误")
			return
		}
		condCol := strings.TrimSpace(parts[0])
		condVal := strings.TrimSpace(parts[1])

		// 查询符合条件的 ID
		query := fmt.Sprintf("SELECT `%s` FROM `%s` WHERE `%s` = ?", currentTable, pkColumn, condCol)
		rows, err := db.Query(query, condVal)
		if err != nil {
			fmt.Printf("❌ 查询失败：%v\n", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				continue
			}
			ids = append(ids, id)
		}
		fmt.Printf("找到 %d 条符合条件的记录\n", len(ids))
	} else {
		fmt.Println("❌ 无效选择")
		return
	}

	if len(ids) == 0 {
		fmt.Println("❌ 没有符合条件的记录")
		return
	}

	// 4. 确认
	fmt.Printf("\n即将批量更新 %d 条记录:\n", len(ids))
	fmt.Printf("  列：%s\n", targetCol.Name)
	fmt.Printf("  新值: %s\n", newVal)
	fmt.Printf("  ID 列表：%s\n", strings.Join(ids, ", "))
	fmt.Print("确认批量修改？(y/N): ")
	confirm := strings.ToLower(promptUser(scanner))
	if confirm != "y" && confirm != "yes" {
		fmt.Println("❌ 已取消")
		return
	}

	// 5. 执行批量更新
	var updateQuery string
	var batchArgs []interface{}
	idArgs := convertToInterface(ids)

	if newVal == "" {
		// SET col = NULL WHERE id IN (...)
		placeholders := strings.Repeat("?,", len(ids))
		placeholders = placeholders[:len(placeholders)-1] // 去掉最后一个逗号
		updateQuery = fmt.Sprintf("UPDATE `%s` SET `%s` = NULL WHERE `%s` IN (%s)", currentTable, targetCol.Name, pkColumn, placeholders)
		batchArgs = idArgs
	} else {
		// SET col = ? WHERE id IN (...)
		placeholders := strings.Repeat("?,", len(ids))
		placeholders = placeholders[:len(placeholders)-1]
		updateQuery = fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE `%s` IN (%s)", currentTable, targetCol.Name, pkColumn, placeholders)
		batchArgs = append([]interface{}{newVal}, idArgs...)
	}

	result, err := db.Exec(updateQuery, batchArgs...)
	if err != nil {
		fmt.Printf("❌ 批量更新失败：%v\n", err)
		return
	}

	affected, _ := result.RowsAffected()
	fmt.Printf("✅ 批量更新成功，影响了 %d 条记录\n", affected)
}

func handleDelete(args []string, scanner *bufio.Scanner) {
	if len(args) < 1 {
		fmt.Printf("❌ 用法：delete <%s>\n", pkColumn)
		return
	}

	idVal := args[0]

	// 确认
	fmt.Printf("⚠️ 确定删除记录 %s = %s 吗？此操作不可恢复！(y/N): ", pkColumn, idVal)
	confirm := strings.ToLower(promptUser(scanner))
	if confirm != "y" && confirm != "yes" {
		fmt.Println("❌ 已取消")
		return
	}

	query := fmt.Sprintf("DELETE FROM `%s` WHERE `%s` = ?", currentTable, pkColumn)
	result, err := db.Exec(query, idVal)
	if err != nil {
		fmt.Printf("❌ 删除失败：%v\n", err)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		fmt.Printf("❌ 记录不存在 (%s = %s)\n", pkColumn, idVal)
	} else {
		fmt.Println("✅ 删除成功")
	}
}

func handleBatchDelete(args []string, scanner *bufio.Scanner) {
	if len(args) < 1 {
		fmt.Printf("❌ 用法：batch-delete <id1,id2,id3,...>\n")
		fmt.Println("示例：batch-delete 1,2,3,4")
		return
	}

	idList := args[0]
	ids := parseIDList(idList)

	if len(ids) == 0 {
		fmt.Println("❌ 无效的 ID 列表")
		return
	}

	// 确认
	fmt.Printf("⚠️ 确定批量删除 %d 条记录吗？(ID: %s)\n", len(ids), strings.Join(ids, ", "))
	fmt.Println("此操作不可恢复！(y/N): ")
	confirm := strings.ToLower(promptUser(scanner))
	if confirm != "y" && confirm != "yes" {
		fmt.Println("❌ 已取消")
		return
	}

	// 执行批量删除
	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1] // 去掉最后一个逗号
	query := fmt.Sprintf("DELETE FROM `%s` WHERE `%s` IN (%s)", currentTable, pkColumn, placeholders)

	result, err := db.Exec(query, convertToInterface(ids)...)
	if err != nil {
		fmt.Printf("❌ 批量删除失败：%v\n", err)
		return
	}

	affected, _ := result.RowsAffected()
	fmt.Printf("✅ 批量删除成功，删除了 %d 条记录\n", affected)
}

// ---------- 导出/导入功能 ----------
func handleExport(args []string) {
	format := "csv"
	filename := ""
	showAll := false

	// 解析参数
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--format", "-f":
			if i+1 < len(args) {
				format = strings.ToLower(args[i+1])
				if format != "csv" && format != "json" {
					fmt.Println("❌ 不支持的格式，仅支持 csv 或 json")
					return
				}
				i++
			}
		case "--file", "-o":
			if i+1 < len(args) {
				filename = args[i+1]
				i++
			}
		case "--all", "-a":
			showAll = true
		}
	}

	// 默认文件名
	if filename == "" {
		if format == "csv" {
			filename = currentTable + ".csv"
		} else {
			filename = currentTable + ".json"
		}
	}

	// 查询所有数据
	limit := 1000
	if showAll {
		var totalCount int
		if err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM `%s`", currentTable)).Scan(&totalCount); err != nil {
			fmt.Printf("❌ 查询总数失败：%v\n", err)
			return
		}
		limit = totalCount
		if limit > 10000 {
			fmt.Printf("⚠️ 警告：记录数 (%d) 超过 10000，导出可能需要较长时间\n", limit)
			fmt.Print("确定继续导出吗？(y/N): ")
			var confirm string
			fmt.Scanln(&confirm)
			if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
				fmt.Println("❌ 已取消")
				return
			}
		}
	}

	query := fmt.Sprintf("SELECT * FROM `%s` LIMIT %d", currentTable, limit)
	rows, err := db.Query(query)
	if err != nil {
		fmt.Printf("❌ 查询失败：%v\n", err)
		return
	}
	defer rows.Close()

	// 收集数据
	var allRows [][]string
	var allRecords []map[string]interface{}

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	// 添加表头
	header := make([]string, len(columns))
	for i := range columns {
		header[i] = columns[i].Name
	}

	count := 0
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			fmt.Printf("❌ 扫描失败：%v\n", err)
			continue
		}

		// CSV 格式
		row := make([]string, len(columns))
		for i := range columns {
			row[i] = formatValueForCSV(values[i])
		}
		allRows = append(allRows, row)

		// JSON 格式
		record := make(map[string]interface{})
		for i := range columns {
			record[columns[i].Name] = values[i]
		}
		allRecords = append(allRecords, record)

		count++
	}

	// 写入文件
	var file *os.File
	if file, err = os.Create(filename); err != nil {
		fmt.Printf("❌ 创建文件失败：%v\n", err)
		return
	}
	defer file.Close()

	if format == "csv" {
		writer := csv.NewWriter(file)
		defer writer.Flush()

		// 写入表头
		if err := writer.Write(header); err != nil {
			fmt.Printf("❌ 写入表头失败：%v\n", err)
			return
		}

		// 写入数据
		for _, row := range allRows {
			if err := writer.Write(row); err != nil {
				fmt.Printf("❌ 写入数据失败：%v\n", err)
				return
			}
		}

		fmt.Printf("✅ 导出成功： %d 条记录到 %s (CSV 格式)\n", count, filename)
	} else {
		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(allRecords); err != nil {
			fmt.Printf("❌ 写入 JSON 失败：%v\n", err)
			return
		}

		fmt.Printf("✅ 导出成功： %d 条记录到 %s (JSON 格式)\n", count, filename)
	}
}

func handleImport(args []string, scanner *bufio.Scanner) {
	if len(args) < 1 {
		fmt.Println("❌ 用法：import <文件名> [--format csv|json] [--dry-run]")
		return
	}

	filename := args[0]
	format := ""
	dryRun := false

	// 解析参数
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--format", "-f":
			if i+1 < len(args) {
				format = strings.ToLower(args[i+1])
				i++
			}
		case "--dry-run":
			dryRun = true
		}
	}

	// 自动检测格式
	if format == "" {
		if strings.HasSuffix(filename, ".csv") {
			format = "csv"
		} else if strings.HasSuffix(filename, ".json") {
			format = "json"
		} else {
			fmt.Println("❌ 无法自动检测文件格式，请指定 --format csv 或 --format json")
			return
		}
	}

	// 读取文件
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("❌ 打开文件失败：%v\n", err)
		return
	}
	defer file.Close()

	if format == "csv" {
		importCSV(file, dryRun, scanner)
	} else {
		importJSON(file, dryRun, scanner)
	}
}

func importCSV(file *os.File, dryRun bool, scanner *bufio.Scanner) {
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Printf("❌ 读取 CSV 失败：%v\n", err)
		return
	}

	if len(records) < 2 {
		fmt.Println("❌ CSV 文件为空或只有表头")
		return
	}

	// 验证表头
	header := records[0]
	if len(header) != len(columns) {
		fmt.Printf("⚠️ 警告：CSV 表头列数 (%d) 与表结构 (%d) 不匹配\n", len(header), len(columns))
		fmt.Print("继续导入吗？(y/N): ")
		var confirm string
		fmt.Scanln(&confirm)
		if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
			fmt.Println("❌ 已取消")
			return
		}
	}

	data := records[1:]
	fmt.Printf("📄 发现 %d 条记录\n", len(data))

	if dryRun {
		fmt.Println("\n🔍 预览导入数据:")
		for i, row := range data {
			if i >= 5 {
				fmt.Println("... (仅预览前 5 条)")
				break
			}
			fmt.Printf("  记录 %d: %v\n", i+1, row)
		}
		fmt.Print("\n确认导入？(y/N): ")
		var confirm string
		fmt.Scanln(&confirm)
		if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
			fmt.Println("❌ 已取消")
			return
		}
	}

	// 执行导入
	insertCount := 0
	failCount := 0

	for i, row := range data {
		// 构造 INSERT 语句
		var colNames []string
		var placeholders []string
		var impArgs []interface{}

		for j, col := range columns {
			if j < len(row) {
				val := row[j]
				if val == "" || val == "\\N" {
					impArgs = append(impArgs, nil)
				} else {
					impArgs = append(impArgs, val)
				}
				placeholders = append(placeholders, "?")
				colNames = append(colNames, "`"+col.Name+"`")
			}
		}

		query := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", currentTable, strings.Join(colNames, ","), strings.Join(placeholders, ","))

		if _, err := db.Exec(query, impArgs...); err != nil {
			fmt.Printf("⚠️ 第 %d 条记录插入失败：%v\n", i+1, err)
			failCount++
			continue
		}
		insertCount++
	}

	fmt.Printf("✅ 导入完成：成功 %d 条，失败 %d 条\n", insertCount, failCount)
}

func importJSON(file *os.File, dryRun bool, scanner *bufio.Scanner) {
	var records []map[string]interface{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&records); err != nil {
		fmt.Printf("❌ 读取 JSON 失败：%v\n", err)
		return
	}

	if len(records) == 0 {
		fmt.Println("❌ JSON 文件为空")
		return
	}

	fmt.Printf("📄 发现 %d 条记录\n", len(records))

	if dryRun {
		fmt.Println("\n🔍 预览导入数据:")
		for i := 0; i < len(records) && i < 5; i++ {
			fmt.Printf("  记录 %d: %v\n", i+1, records[i])
		}
		if len(records) > 5 {
			fmt.Println("... (仅预览前 5 条)")
		}
		fmt.Print("\n确认导入？(y/N): ")
		var confirm string
		fmt.Scanln(&confirm)
		if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
			fmt.Println("❌ 已取消")
			return
		}
	}

	// 执行导入
	insertCount := 0
	failCount := 0

	for i, record := range records {
		var colNames []string
		var placeholders []string
		var impArgs []interface{}

		for _, col := range columns {
			if val, ok := record[col.Name]; ok {
				colNames = append(colNames, "`"+col.Name+"`")
				placeholders = append(placeholders, "?")
				impArgs = append(impArgs, val)
			}
		}

		if len(colNames) == 0 {
			fmt.Printf("⚠️ 第 %d 条记录没有有效列\n", i+1)
			failCount++
			continue
		}

		query := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", currentTable, strings.Join(colNames, ","), strings.Join(placeholders, ","))

		if _, err := db.Exec(query, impArgs...); err != nil {
			fmt.Printf("⚠️ 第 %d 条记录插入失败：%v\n", i+1, err)
			failCount++
			continue
		}
		insertCount++
	}

	fmt.Printf("✅ 导入完成：成功 %d 条，失败 %d 条\n", insertCount, failCount)
}

// 辅助函数：解析 ID 列表
func parseIDList(idList string) []string {
	parts := strings.Split(idList, ",")
	var ids []string
	for _, p := range parts {
		id := strings.TrimSpace(p)
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// 辅助函数：将字符串切片转换为 interface{} 切片
func convertToInterface(strs []string) []interface{} {
	result := make([]interface{}, len(strs))
	for i, s := range strs {
		result[i] = s
	}
	return result
}

// 辅助函数：格式化值用于 CSV
func formatValueForCSV(v interface{}) string {
	if v == nil {
		return ""
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprintf("%v", v)
}

// ---------- 辅助函数 ----------
func parseCommandLine(line string) []string {
	var parts []string
	var current strings.Builder
	inQuotes := false
	quoteChar := rune(0)

	for _, r := range line {
		switch {
		case r == '"' || r == '\'':
			if inQuotes && r == quoteChar {
				inQuotes = false
				quoteChar = 0
			} else if !inQuotes {
				inQuotes = true
				quoteChar = r
			} else {
				current.WriteRune(r)
			}
		case r == ' ' && !inQuotes:
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

func promptUser(scanner *bufio.Scanner) string {
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func printColumnHeaders() {
	fmt.Println(strings.Repeat("-", 100))
	for _, col := range columns {
		fmt.Printf("%-20s", col.Name)
	}
	fmt.Println()
	fmt.Println(strings.Repeat("-", 100))
}

func printRow(values []interface{}) {
	for _, v := range values {
		display := formatValue(v)
		// 截断过长的内容
		if len(display) > 20 {
			display = display[:17] + "..."
		}
		fmt.Printf("%-20s", display)
	}
	fmt.Println()
}

func formatValue(v interface{}) string {
	if v == nil {
		return "<NULL>"
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprintf("%v", v)
}