# 更新日志 (Changelog)

## [1.0.0] - 2026-04-10

### 🎉 首次正式发布

#### ✨ 新增功能

**核心功能**
- 智能自适应表结构，无需预定义 schema
- 交互式向导式增删改查操作
- 自动发现并列出所有数据库表

**查询功能**
- `list` 命令支持分页：`--page`, `--limit`, `--all`
- `search` 命令支持模糊查询（LIKE）
- `get` 命令查看单条记录详情
- 显示总记录数和当前页范围

**批量操作**
- `batch-update` 批量修改记录
  - 支持指定 ID 列表
  - 支持条件查询选择记录
- `batch-delete` 批量删除记录
  - 逗号分隔的 ID 列表

**导入导出**
- `export` 导出数据
  - 支持 CSV 格式（默认）
  - 支持 JSON 格式
  - 支持自定义文件名
  - 支持导出全部记录
- `import` 导入数据
  - 自动检测文件格式
  - 支持 CSV 和 JSON
  - 支持 `--dry-run` 预览模式
  - 显示导入统计（成功/失败）

**启动配置**
- 命令行参数支持
  - `-u, -user`: 数据库用户名
  - `-p, -password`: 数据库密码
  - `-host`: 数据库主机
  - `-port`: 数据库端口
  - `-d, -database`: 数据库名称
  - `-t, -table`: 启动时指定初始表
  - `-a, -auto-table`: 自动选择第一个表
- 环境变量支持
  - `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_NAME`
- 配置文件支持（`.env`）
- 优先级：命令行 > 环境变量 > `.env` > 默认值

#### 🔒 安全特性
- 所有 SQL 查询使用参数化，防止 SQL 注入
- 删除、批量操作等危险操作需要二次确认
- 导出/查询超过 10000 条记录需二次确认
- 禁止批量修改主键列
- 批量导入时单条失败不影响其他记录

#### 📚 文档
- 完整的 README.md 使用指南
- DESIGN.md 设计文档
- .env.example 配置模板
- 7 个详细使用示例

#### 🛠️ 技术细节
- 使用 `go-sql-driver/mysql` 驱动
- 纯命令行，无外部运行时依赖
- 支持 Go 1.21+
- 跨平台编译（Linux, macOS, Windows）

#### 📦 项目结构
```
mysql-cli-tool/
├── main.go           # 主程序 (34KB)
├── go.mod            # Go 模块定义
├── go.sum            # 依赖校验
├── .env.example      # 环境变量模板
├── .gitignore        # Git 忽略配置
├── README.md         # 使用指南
├── CHANGELOG.md      # 更新日志
└── docs/
    └── DESIGN.md     # 设计文档
```

#### 📊 统计
- 代码行数：~800 行
- 提交次数：8 次
- 功能命令：15+ 个
- 文档字数：~6000 字

---

## [Unreleased]

### 计划中功能
- [ ] 排序支持 (`--order`)
- [ ] 命令历史记录
- [ ] 事务管理 (`begin`, `commit`, `rollback`)
- [ ] 自定义 SQL 查询模式
- [ ] 多数据库连接管理
- [ ] 批量新增记录
- [ ] 数据备份/恢复功能
- [ ] 表数据对比工具
- [ ] 性能监控和统计

---

## 版本说明

### 升级指南
从早期版本升级无需特殊操作，直接替换可执行文件即可：
```bash
# 下载新版本
go build -o mysql-cli

# 替换旧版本
cp mysql-cli /usr/local/bin/
```

### 兼容性
- **Go 版本**: 1.21+
- **MySQL 版本**: 5.7+, 8.0+
- **操作系统**: Linux, macOS, Windows
- **架构**: amd64, arm64

### 已知问题
- 超大字段（>64KB）在 CSV 导出时可能被截断
- JSON 导入时不支持嵌套对象
- 不支持存储过程和触发器

### 反馈渠道
- 提交 Issue: [GitHub Issues](https://github.com/your-repo/issues)
- 功能建议: [Feature Requests](https://github.com/your-repo/discussions)

---

*最后更新：2026-04-10*
*维护者：OpenClaw Agent*
