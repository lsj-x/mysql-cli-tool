# MySQL CLI Tool - 快速参考卡

## 🚀 启动命令

```bash
# 交互式启动（默认）
mysql-cli

# 指定数据库和表
mysql-cli -u root -p secret -d test -t users

# 自动选择第一个表
mysql-cli -a

# 使用环境变量
source .env && mysql-cli
```

## 📋 常用命令

### 查询
```bash
list                    # 显示前 100 条
list -p 2 -l 50        # 第 2 页，每页 50 条
list -a                # 显示全部
search username alice  # 模糊查询
get 123                # 查看单条
```

### 操作
```bash
add                    # 新增记录
update                 # 修改单条
batch-update           # 批量修改
delete 123             # 删除单条
batch-delete 1,2,3     # 批量删除
```

### 导入导出
```bash
export                # 导出 CSV
export -f json        # 导出 JSON
export -o backup.csv  # 指定文件名
import data.csv       # 导入 CSV
import data.json --dry-run  # 预览导入
```

### 其他
```bash
tables    # 切换表
desc      # 表结构
help      # 帮助
exit      # 退出
```

## ⚙️ 启动参数

| 参数 | 简写 | 说明 |
|------|------|------|
| `-user` | `-u` | 用户名 |
| `-password` | `-p` | 密码 |
| `-host` | - | 主机 |
| `-port` | - | 端口 |
| `-database` | `-d` | 数据库 |
| `-table` | `-t` | 初始表 |
| `-auto-table` | `-a` | 自动选表 |

## 🔐 环境变量

```bash
DB_USER=root
DB_PASSWORD=secret
DB_HOST=localhost
DB_PORT=3306
DB_NAME=mydb
```

## 💡 快捷技巧

```bash
# 导出并导入（数据迁移）
mysql-cli -t users -e "export -o users_backup.csv"
mysql-cli -t new_users -e "import users_backup.csv"

# 批量更新状态
batch-update
→ 列：status
→ 新值：inactive
→ 方式：2 (条件)
→ 条件：last_login < 2024-01-01

# 分页浏览大表
list -p 1 -l 100  # 第 1 页
list -p 2 -l 100  # 第 2 页
```

---
*版本：v1.0.0 | 更多帮助：mysql-cli --help*
