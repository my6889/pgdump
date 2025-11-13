package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// readDatabaseListFromFile 从 db.txt 文件读取数据库列表
// 如果文件不存在或没有有效的库名，返回 nil, nil
func readDatabaseListFromFile() ([]string, error) {
	file, err := os.Open("./db.txt")
	if err != nil {
		// 如果文件不存在，返回 nil, nil 表示使用默认方式
		return nil, nil
	}
	defer file.Close()

	var databases []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		databases = append(databases, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read db.txt: %v", err)
	}

	// 如果没有有效的库名，返回 nil
	if len(databases) == 0 {
		return nil, nil
	}

	return databases, nil
}

func getDatabaseList() ([]string, error) {
	// 使用 psql 命令查询所有数据库
	// 排除数据库 template0, template1
	cmd := exec.Command("psql", "-U", "postgres", "-t", "-c", 
		"SELECT datname FROM pg_database WHERE datistemplate = false;")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to query databases: %v", err)
	}

	var databases []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		dbName := strings.TrimSpace(scanner.Text())
		if dbName != "" {
			databases = append(databases, dbName)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to parse database list: %v", err)
	}

	return databases, nil
}

func pgdump(db_name string) {
    date := time.Now().Format("20060102150405")
    arg := ("pg_dump -d " + db_name + " | gzip -c > dbs-" + db_name + "-" + date + ".sql.gz")
    cmd := exec.Command("bash","-c", arg)
    output, err := cmd.CombinedOutput()
    if err != nil {
        fmt.Printf("Error backing up database %s: %s\n", db_name, err)
        fmt.Printf("Details: %s\n", string(output))
    }
}

func pgdumpall() {
    date := time.Now().Format("20060102150405")
    arg := ("pg_dumpall | gzip -c > all-database-" + date + ".sql.gz")
    cmd := exec.Command("bash","-c", arg)
    output, err := cmd.CombinedOutput()
    if err != nil {
        fmt.Printf("Error backing up all databases: %s\n", err)
        fmt.Printf("Details: %s\n", string(output))
    }
}

// ArchiveConfig 存储归档配置
type ArchiveConfig struct {
	DbsDays int // 分库备份保留天数
	AllDays int // 全库备份保留天数
}

// readArchiveRules 读取 archive-rules 文件并解析配置
// 如果文件不存在或没有有效配置，返回 nil, nil 表示不清理备份文件
func readArchiveRules() (*ArchiveConfig, error) {
	file, err := os.Open("./archive-rules")
	if err != nil {
		// 如果文件不存在，返回 nil 表示不清理备份文件
		return nil, nil
	}
	defer file.Close()

	config := &ArchiveConfig{
		DbsDays: 0, // 初始化为 0，表示未设置
		AllDays: 0, // 初始化为 0，表示未设置
	}

	hasValidConfig := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, "=")
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 解析天数（支持 "15" 或 "15d" 格式）
		daysStr := strings.TrimSuffix(value, "d")
		days, err := strconv.Atoi(daysStr)
		if err != nil {
			fmt.Printf("Error: Invalid value '%s' for key '%s' in archive-rules. Please set it to a positive integer.\n", value, key)
			continue
		}

		// 验证是否为正整数
		if days <= 0 {
			fmt.Printf("Error: Invalid value '%s' for key '%s' in archive-rules. Please set it to a positive integer (> 0).\n", value, key)
			continue
		}

		switch key {
		case "dbs":
			config.DbsDays = days
			hasValidConfig = true
		case "all":
			config.AllDays = days
			hasValidConfig = true
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// 如果没有找到任何有效配置，返回 nil 表示不清理
	if !hasValidConfig {
		return nil, nil
	}

	// 检查是否有未设置的配置项，并输出提示
	if config.DbsDays == 0 {
		fmt.Println("Warning: 'dbs' configuration not set in archive-rules, keeping 'dbs' backup files indefinitely.")
	}
	if config.AllDays == 0 {
		fmt.Println("Warning: 'all' configuration not set in archive-rules, keeping 'all' backup files indefinitely.")
	}

	return config, nil
}

// cleanOldBackups 清理旧的备份文件
// 使用文件的修改时间（类似 find -mtime）来判断是否删除
func cleanOldBackups(backupType string, retentionDays int) error {
	if retentionDays <= 0 {
		return nil // 不清理
	}

	// 计算截止时间：当前时间减去保留天数
	// 类似 find -mtime +n 的逻辑，删除修改时间在 n 天之前的文件
	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)
	fmt.Printf("Deleting %s backups older than %d days (modified before %s)\n", 
		backupType, retentionDays, cutoffTime.Format("2006-01-02 15:04:05"))

	var pattern string
	if backupType == "dbs" {
		// 匹配分库备份文件：dbs-{dbname}-{date}.sql.gz
		pattern = "dbs-*-*.sql.gz"
	} else if backupType == "all" {
		// 匹配全库备份文件：all-database-{date}.sql.gz
		pattern = "all-database-*.sql.gz"
	} else {
		return fmt.Errorf("unknown backup type: %s", backupType)
	}

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to find backup files: %v", err)
	}

	deletedCount := 0
	for _, file := range matches {
		fileInfo, err := os.Stat(file)
		if err != nil {
			continue
		}

		// 使用文件的修改时间判断（类似 find -mtime）
		modTime := fileInfo.ModTime()
		
		// 如果文件修改时间早于截止时间，删除文件
		if modTime.Before(cutoffTime) {
			fmt.Printf("Deleting old backup: %s (modified: %s)\n", 
				file, modTime.Format("2006-01-02 15:04:05"))
			if err := os.Remove(file); err != nil {
				fmt.Printf("Error deleting file %s: %v\n", file, err)
			} else {
				deletedCount++
			}
		}
	}

	fmt.Printf("Deleted %d old %s backup files\n", deletedCount, backupType)
	return nil
}

func printHelp() {
	fmt.Println("Usage: pgdumper [OPTIONS]")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  --dbs      Backup each database separately except template database")
	fmt.Println("  --all      Backup all databases using pg_dumpall")
	fmt.Println("  --help     Show this help message")
}

func main() {
	dbsFlag := flag.Bool("dbs", false, "Backup each database separately")
	allFlag := flag.Bool("all", false, "Backup all databases using pg_dumpall")
	helpFlag := flag.Bool("help", false, "Show help message")
	flag.Parse()

	// 显示帮助信息
	if *helpFlag {
		printHelp()
		return
	}

	// 如果没有指定任何参数，显示帮助信息
	if !*dbsFlag && !*allFlag {
		printHelp()
		return
	}

	// 读取归档配置
	archiveConfig, err := readArchiveRules()
	if err != nil {
		fmt.Printf("Warning: failed to read archive-rules: %v\n", err)
	}

	// 执行分库备份
	if *dbsFlag {
		var databases []string
		
		// 优先读取 db.txt 文件
		dbsFromFile, err := readDatabaseListFromFile()
		if err != nil {
			fmt.Printf("Warning: failed to read db.txt: %v\n", err)
			// 继续使用默认方式
		}
		
		// 如果 db.txt 存在且有效内容，使用文件中的库列表
		if dbsFromFile != nil && len(dbsFromFile) > 0 {
			databases = dbsFromFile
			fmt.Println("Using database list from db.txt")
		} else {
			// 否则自动获取所有数据库列表
			fmt.Println("db.txt not found or empty, by default, all non-template databases will be backed up separately.")
			var errGetDb error
			databases, errGetDb = getDatabaseList()
			if errGetDb != nil {
				fmt.Printf("Error getting database list: %s\n", errGetDb)
				return
			}
		}

		// 备份所有获取到的数据库
		fmt.Printf("Found %d databases to backup\n", len(databases))
		for _, dbName := range databases {
			date := time.Now().Format("2006-01-02 15:04:05")
			fmt.Println("Dumping database " + dbName + " at " + date)
			pgdump(dbName)
		}

		// 清理旧的备份文件（只有当 archive-rules 存在时才清理）
		if archiveConfig != nil {
			if err := cleanOldBackups("dbs", archiveConfig.DbsDays); err != nil {
				fmt.Printf("Warning: failed to clean old backups: %v\n", err)
			}
		} else {
			fmt.Println("archive-rules configuration not found or invalid, keeping 'dbs' backup files indefinitely.")
		}
	}

	// 执行全库备份
	if *allFlag {
		date := time.Now().Format("2006-01-02 15:04:05")
		fmt.Println("Dumping all databases at " + date)
		pgdumpall()

		// 清理旧的备份文件（只有当 archive-rules 存在时才清理）
		if archiveConfig != nil {
			if err := cleanOldBackups("all", archiveConfig.AllDays); err != nil {
				fmt.Printf("Warning: failed to clean old backups: %v\n", err)
			}
		} else {
			fmt.Println("archive-rules configuration not found or invalid, keeping 'all' backup files indefinitely.")
		}
	}
}
