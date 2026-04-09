# MySQL CLI Tool 🐬

一个基于 Go 语言开发的 MySQL 交互式命令行工具，提供友好的数据库操作体验。

## 功能特性

- ✅ **交互式 Shell**: 类似 MySQL 客户端的交互体验
- 📋 **表管理**: 列出和切换数据库表
- 🔍 **数据查询**: 支持列表、搜索、单条记录查询
- ➕ **数据操作**: 向导式新增、修改、删除记录
- 🎯 **智能提示**: 自动识别主键、字段类型
- 🔐 **环境配置**: 通过环境变量管理数据库连接

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库连接

复制环境变量模板并修改：

```bash
cp .env.example .env
# 编辑 .env 文件，填入你的数据库信息
```

或者直接在命令行设置环境变量：

```bash
export DB_USER=root
export DB_PASSWORD=your_password
export DB_HOST=localhost
export DB_PORT=3306
export DB_NAME=models
```

### 3. 编译运行

```bash
go build -o mysql-cli
./mysql-cli
```

## 使用指南

启动后输入 `help` 查看可用命令：

```
mysql-cli> help

  可用命令:
    tables / switch      列出所有表并切换当前操作表
    desc                 显示当前表结构
    list                 列出当前表所有记录（最多 100 条）
    search <列名> <关键字>  模糊查询（LIKE '%关键字%'）
    get <id>             根据主键查看单条记录详情
    add                  向导式新增记录
    update               向导式修改记录
    delete <id>          根据主键删除记录（需确认）
    exit / quit          退出程序
    help                 显示此帮助信息
```

### 示例

#### 1. 切换表

```
mysql-cli> tables

📋 数据库中的表：
 1. users
 2. orders
 3. products

请输入序号选择表：1

✅ 当前表切换为：users (主键：id)
users>
```

#### 2. 查看表结构

```
users> desc

表 users 结构:
列名                 类型                 可空        主键
------------------------------------------------------------
id                   int                  NOT NULL   ✓
username             varchar              NULL       
email                varchar              NULL       
created_at           datetime             NOT NULL   
```

#### 3. 查询数据

```
users> list

表 users 的记录 (最多 100 条):
----------------------------------------------------------------------------------------------------
id                  username            email                 created_at           
----------------------------------------------------------------------------------------------------
1                   alice               alice@example.com     2024-01-01 10:00:00  
2                   bob                 bob@example.com       2024-01-02 11:30:00  
共 2 条记录
```

#### 4. 搜索数据

```
users> search username ali

搜索结果 (列 username 包含 'ali'):
----------------------------------------------------------------------------------------------------
id                  username            email                 created_at           
----------------------------------------------------------------------------------------------------
1                   alice               alice@example.com     2024-01-01 10:00:00  
共 1 条记录
```

#### 5. 新增记录

```
users> add

📝 新增记录 (输入值，留空表示 NULL):
username (varchar): charlie
email (varchar): charlie@example.com
created_at (datetime): 2024-01-03 09:00:00

✅ 插入成功，新记录 ID: 3
```

#### 6. 修改记录

```
users> update

[列出记录...]
请输入要修改的记录的 id 值：1

当前记录内容:
 id (int): 1
 username (varchar): alice
 email (varchar): alice@example.com
 created_at (datetime): 2024-01-01 10:00:00

请输入要修改的列名：email
当前值：alice@example.com
新值 (留空设为 NULL): alice_new@example.com

即将更新 email = alice_new@example.com (原值：alice@example.com)
确认修改？(y/N): y

✅ 更新成功
```

#### 7. 删除记录

```
users> delete 3

⚠️ 确定删除记录 id = 3 吗？此操作不可恢复！(y/N): y

✅ 删除成功
```

## 环境变量说明

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `DB_USER` | 数据库用户名 | `root` |
| `DB_PASSWORD` | 数据库密码 | `` (空) |
| `DB_HOST` | 数据库主机地址 | `localhost` |
| `DB_PORT` | 数据库端口 | `3306` |
| `DB_NAME` | 数据库名称 | `models` |

## 项目结构

```
mysql-cli-tool/
├── main.go           # 主程序
├── go.mod            # Go 模块定义
├── go.sum            # 依赖校验
├── .env.example      # 环境变量模板
├── .gitignore        # Git 忽略配置
└── README.md         # 项目说明
```

## 开发

### 编译

```bash
go build -o mysql-cli
```

### 运行测试

```bash
go run main.go
```

## 注意事项

- ⚠️ **删除操作不可恢复**，执行前会要求确认
- 🚫 **不建议修改主键列**，建议使用删除 + 新增
- 📊 **list 命令默认限制 100 条**，避免数据量过大
- 🔐 **生产环境请勿将 .env 文件提交到版本控制**

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！
