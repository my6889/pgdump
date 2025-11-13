# PostgreSQL 数据库备份工具

一个自动化的 PostgreSQL 数据库备份工具，支持分库备份和全库备份，并自动清理过期备份文件。

## 功能特性

- ✅ **灵活的库列表管理**：优先读取 `db.txt` 文件指定要备份的库，如不存在则自动发现所有数据库
- ✅ **自动发现数据库**：当 `db.txt` 不存在或为空时，自动获取 PostgreSQL 中所有非模板数据库列表
- ✅ **分库备份**：支持对每个数据库单独备份（排除模板数据库 template0、template1）
- ✅ **全库备份**：支持使用 `pg_dumpall` 进行全库备份
- ✅ **自动压缩**：备份文件自动使用 gzip 压缩
- ✅ **自动清理**：根据配置自动删除过期的备份文件
- ✅ **参数验证**：严格验证配置参数，只接受正整数，并提示错误信息
- ✅ **详细的错误输出**：备份失败时输出详细的错误信息和 PostgreSQL 的错误日志
- ✅ **灵活配置**：通过 `archive-rules` 文件配置备份保留时间

## 使用方法

### 基本命令

```bash
# 显示帮助信息
./pgdump-v1.2-linux-amd64 --help

# 执行分库备份（每个数据库单独备份）
./pgdump-v1.2-linux-amd64 --dbs

# 执行全库备份（使用 pg_dumpall）
./pgdump-v1.2-linux-amd64 --all
```

### 命令选项

- `--dbs`: 对每个数据库单独进行备份（排除模板数据库）
- `--all`: 使用 `pg_dumpall` 备份所有数据库
- `--help`: 显示帮助信息

## 备份文件命名规则

### 分库备份文件

格式：`dbs-{数据库名}-{时间戳}.sql.gz`

示例：
- `dbs-mydb-20240115143025.sql.gz`
- `dbs-testdb-20240115143025.sql.gz`

### 全库备份文件

格式：`all-database-{时间戳}.sql.gz`

示例：
- `all-database-20240115143025.sql.gz`

时间戳格式：`YYYYMMDDHHmmss`（年月日时分秒）

## 配置说明

### db.txt 文件（可选）

在程序运行目录下创建 `db.txt` 文件，用于指定要备份的数据库列表。如不创建此文件，程序将自动发现所有非模板数据库。

#### 文件格式

```ini
# 在此设置分库备份时，需要备份哪些库。每行写一个，注意不要有空格。
# 如果无此配置文件，或者此配置文件中无有效的库名，则默认分别备份所有的库。
postgres
db_auth
db_info
```

#### 配置行为

- **文件不存在**：自动查询 PostgreSQL 并备份所有非模板数据库
- **文件存在但为空**：自动查询 PostgreSQL 并备份所有非模板数据库
- **文件存在但只有注释**：自动查询 PostgreSQL 并备份所有非模板数据库
- **文件存在且有有效库名**：只备份文件中指定的库

#### 优先级

程序的库列表获取优先级：
1. 如果 `db.txt` 存在且包含有效库名，使用文件中的列表
2. 否则，自动查询 PostgreSQL 数据库获取所有非模板库列表

### archive-rules 文件

在程序运行目录下创建 `archive-rules` 文件，用于配置备份文件的保留时间。

#### 文件格式

```ini
# 在此设置备份文件的保留时间，dbs为分库备份保留时间，all为全库备份保留时间，单位为天，超过此时间将自动删除备份文件。
# Set the retention time for backup files here, where 'dbs' is the retention time for individual database backups and 'all' is the retention time for full database backups, measured in days. Backup files exceeding this time will be automatically deleted.
dbs=15
all=10
```

#### 配置项说明

- `dbs`: 分库备份文件的保留天数（单位：天，必须为正整数）
- `all`: 全库备份文件的保留天数（单位：天，必须为正整数）

#### 参数验证

- **只接受正整数**：配置值必须为 > 0 的整数
- **支持格式**：
  - `15`：正整数
  - `15d`：整数加 `d` 后缀（向后兼容）
- **不支持的格式**（会输出错误提示并跳过）：
  - `1.5`：浮点数 ❌
  - `-5`：负整数 ❌
  - `0`：零 ❌
  - `abc`：非数字 ❌

示例错误信息：
```
Error: Invalid value '1.5' for key 'dbs' in archive-rules. Please set it to a positive integer.
Error: Invalid value '-5' for key 'all' in archive-rules. Please set it to a positive integer (> 0).
```

#### 配置行为

- **文件不存在**：不清理任何备份文件，无限期保留
- **文件存在但为空**：不清理任何备份文件，无限期保留
- **文件存在但只有注释**：不清理任何备份文件，无限期保留
- **文件存在且有有效配置**：按照配置的保留天数自动清理过期文件

#### 清理机制

- 使用文件的修改时间（类似 `find -mtime`）来判断是否删除
- 删除修改时间早于（当前时间 - 保留天数）的文件
- 支持部分配置：如果只设置了 `dbs` 或 `all`，则只清理对应类型的备份文件
- 如果某个配置项未设置（为 0），会输出警告信息，该类型备份不被清理

#### 配置项未设置时的提示

如果 `archive-rules` 存在但某个配置项未设置，程序会输出提示：
```
Warning: 'dbs' configuration not set in archive-rules, keeping 'dbs' backup files indefinitely.
Warning: 'all' configuration not set in archive-rules, keeping 'all' backup files indefinitely.
```

## 依赖要求

- PostgreSQL 客户端工具（`psql`、`pg_dump`、`pg_dumpall`）
- `bash` 和 `gzip`（用于压缩备份文件）
- 运行用户需要有访问 PostgreSQL 的权限

### PostgreSQL 连接配置

程序默认使用以下方式连接 PostgreSQL：
- 用户：`postgres`
- 主机：127.0.0.1
- 端口：5432
- 通过环境变量或PostgreSQL默认配置连接

**重要说明**：代码中的 `psql`、`pg_dump`、`pg_dumpall` 命令均没有指定数据库的 IP 和端口，使用的是默认值。如果需要连接远程数据库或使用非默认端口，可以通过以下方法配置，**无需修改代码**。

#### 方法 1：环境变量（推荐）

PostgreSQL 客户端工具会自动读取环境变量，这是最简单且无需修改代码的方法。

**基本配置**：

```bash
# 设置连接参数
export PGHOST=192.168.1.100    # 数据库 IP 地址
export PGPORT=5432             # 数据库端口
export PGUSER=postgres         # 数据库用户名
export PGPASSWORD=yourpassword # 数据库密码（可选，建议使用 .pgpass 文件）

# 执行备份
./pgdump-v1.2-linux-amd64 --dbs
```

**环境变量说明**：

- `PGHOST`: PostgreSQL 主机地址（IP 或主机名）
- `PGPORT`: PostgreSQL 端口（默认 5432）
- `PGUSER`: PostgreSQL 用户名（默认 postgres）
  - 注意：代码中 `getDatabaseList()` 使用了 `psql -U postgres`，会覆盖此设置
  - `pg_dump` 和 `pg_dumpall` 会使用此环境变量
- `PGPASSWORD`: PostgreSQL 密码（不推荐在环境变量中设置，建议使用 `.pgpass` 文件）

**使用方式**：

```bash
# 方式 1: 直接在命令行设置（仅本次有效）
PGHOST=192.168.1.100 PGPORT=5432 PGUSER=postgres ./pgdump-v1.2-linux-amd64 --dbs

# 方式 2: 导出环境变量（当前会话有效）
export PGHOST=192.168.1.100
export PGPORT=5432
export PGUSER=postgres
./pgdump-v1.2-linux-amd64 --dbs

# 方式 3: 在 ~/.bashrc 或 ~/.bash_profile 中设置（永久生效）
echo 'export PGHOST=192.168.1.100' >> ~/.bashrc
echo 'export PGPORT=5432' >> ~/.bashrc
echo 'export PGUSER=postgres' >> ~/.bashrc
source ~/.bashrc
```

#### 方法 2：.pgpass 文件（推荐用于密码管理）

如果不想在环境变量中设置密码，可以使用 `.pgpass` 文件，更安全且方便。

**创建 .pgpass 文件**：

在用户主目录创建 `~/.pgpass` 文件：

```bash
# 格式：hostname:port:database:username:password
192.168.1.100:5432:*:postgres:yourpassword
```

**设置文件权限**（必须，否则 PostgreSQL 工具会忽略此文件）：

```bash
chmod 600 ~/.pgpass
```

**配置环境变量**（不需要设置 PGPASSWORD）：

```bash
export PGHOST=192.168.1.100
export PGPORT=5432
export PGUSER=postgres
# 不需要设置 PGPASSWORD，会从 .pgpass 文件读取

./pgdump-v1.2-linux-amd64 --dbs
```

**.pgpass 文件格式说明**：

```
hostname:port:database:username:password
```

- `hostname`: 主机地址（`*` 表示所有主机）
- `port`: 端口号（`*` 表示所有端口）
- `database`: 数据库名（`*` 表示所有数据库）
- `username`: 用户名（`*` 表示所有用户）
- `password`: 密码


#### 方法 3：连接字符串/URI

通过 `PGDATABASE` 环境变量使用连接字符串：

```bash
export PGDATABASE="postgresql://postgres:password@192.168.1.100:5432/postgres"
./pgdump-v1.2-linux-amd64 --dbs
```

#### 配置优先级

PostgreSQL 客户端工具的配置优先级（从高到低）：
1. 命令行参数（如 `-h`, `-p`, `-U`）
2. 环境变量（`PGHOST`, `PGPORT`, `PGUSER` 等）
3. 默认值（localhost, 5432, 当前系统用户）

**注意事项**：

- 代码中 `getDatabaseList()` 使用了 `psql -U postgres`，这会覆盖 `PGUSER` 环境变量
- 但 `PGHOST` 和 `PGPORT` 会被所有命令使用（代码中未指定 `-h` 和 `-p`）
- `pg_dump` 和 `pg_dumpall` 会完全使用环境变量配置
- 建议使用 `.pgpass` 文件管理密码，避免在环境变量或脚本中明文存储密码

## 使用示例

### 示例 1：使用 db.txt 指定库进行分库备份

**创建 db.txt 文件**：
```ini
# 在此设置分库备份时，需要备份哪些库
postgres
db_auth
db_info
```

**执行备份**：
```bash
./pgdump-v1.2-linux-amd64 --dbs
```

**输出示例**：
```
Using database list from db.txt
Found 3 databases to backup
Dumping database postgres at 2025-11-13 15:30:25
Dumped  database postgres at 2025-11-13 15:30:26
Dumping database db_auth at 2025-11-13 15:30:26
Dumped  database db_auth at 2025-11-13 15:30:27
Dumping database db_info at 2025-11-13 15:30:27
Dumped  database db_info at 2025-11-13 15:30:28
Deleting dbs backups older than 15 days (modified before 2025-10-29 15:30:25)
Deleted 0 old dbs backup files
```

### 示例 2：无 db.txt 文件时自动发现所有库

**删除或不创建 db.txt 文件**，执行备份：

```bash
./pgdump-v1.2-linux-amd64 --dbs
```

**输出示例**：
```
db.txt not found or empty, by default, all non-template databases will be backed up separately.
Found 5 databases to backup
Dumping database postgres at 2025-11-13 15:30:25
Dumped  database postgres at 2025-11-13 15:30:26
Dumping database db_auth at 2025-11-13 15:30:26
...
```

### 示例 3：全库备份

```bash
./pgdump-v1.2-linux-amd64 --all
```

**输出示例**：
```
Dumping all databases at 2025-11-13 15:30:25
Dumped  all databases at 2025-11-13 15:30:35
Deleting all backups older than 10 days (modified before 2025-11-03 15:30:25)
Deleted 1 old all backup files
```

### 示例 4：无效的 archive-rules 配置

**archive-rules 文件内容**：
```ini
dbs=1.5
all=-5
```

**执行备份**：
```bash
./pgdump-v1.2-linux-amd64 --dbs
```

**输出示例**：
```
Error: Invalid value '1.5' for key 'dbs' in archive-rules. Please set it to a positive integer.
Error: Invalid value '-5' for key 'all' in archive-rules. Please set it to a positive integer (> 0).
Warning: 'dbs' configuration not set in archive-rules, keeping 'dbs' backup files indefinitely.
Warning: 'all' configuration not set in archive-rules, keeping 'all' backup files indefinitely.
db.txt not found or empty, by default, all non-template databases will be backed up separately.
Found 3 databases to backup
...
```

### 示例 5：无限期保留备份

删除 `archive-rules` 文件，程序将不会清理任何备份文件：

```bash
# 删除 archive-rules 文件
rm archive-rules

# 执行备份
./pgdump-v1.2-linux-amd64 --dbs
```

**输出示例**：
```
Found 3 databases to backup
Dumping database mydb at 2025-11-13 15:30:25
Dumped  database mydb at 2025-11-13 15:30:26
archive-rules not found, keeping all backup files indefinitely.
```

## 错误排查

### 问题：备份失败，显示详细错误信息

**示例输出**：
```
Dumping database attack_defense_v2 at 2025-11-13 14:58:26
Error backing up database attack_defense_v2: exit status 1
Details: pg_dump: error: connection to server at "localhost" (127.0.0.1), port 5432 failed
	Is the server running locally and accepting connections on Unix domain socket "/var/run/postgresql/.s.PGSQL.5432"?
Dumped  database attack_defense_v2 at 2025-11-13 14:58:26
```

**可能原因和解决方案**：

1. **PostgreSQL 服务未运行**
   - 检查 PostgreSQL 是否启动
   - 启动命令：`systemctl start postgresql`

2. **连接参数错误**
   - 检查 `PGHOST`、`PGPORT`、`PGUSER` 环境变量
   - 确认是否使用了正确的主机和端口
   - 查看配置章节了解如何设置连接参数

3. **权限不足**
   - 确认用户是否有访问数据库的权限
   - 尝试使用 `psql -U postgres` 手动连接测试

4. **认证失败**
   - 检查 `PGPASSWORD` 或 `.pgpass` 文件是否配置正确
   - 验证用户名和密码是否正确