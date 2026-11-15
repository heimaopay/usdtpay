package cmd

import "github.com/urfave/cli/v3"

var SQLiteFlag = &cli.StringFlag{
	Name:    "sqlite",
	Value:   "/var/lib/bepusdt/sqlite.db",
	Usage:   "SQLite 数据库文件路径",
	Sources: cli.EnvVars("SQLITE"),
}

var PostgresDSNFlag = &cli.StringFlag{
	Name:    "postgres",
	Value:   "",
	Usage:   "PostgreSQL 数据库连接字符串 (DSN)，例如: postgres://user:password@localhost:5432/bepusdt?sslmode=disable&connect_timeout=3",
	Sources: cli.EnvVars("POSTGRESQL_DSN"),
}

var LogFlag = &cli.StringFlag{
	Name:    "log",
	Value:   "/var/log/bepusdt/",
	Usage:   "日志文件保存路径",
	Sources: cli.EnvVars("LOG"),
}

var ListenFlag = &cli.StringFlag{
	Name:    "listen",
	Value:   ":8080",
	Usage:   "监听地址，格式为 ip:port，例如 :8080",
	Sources: cli.EnvVars("LISTEN"),
}

var AdminUsernameFlag = &cli.StringFlag{
	Name:  "username",
	Usage: "（reset 专用）自定义管理员账号，留空则随机生成；3-32 位字母/数字/下划线",
}

var AdminPasswordFlag = &cli.StringFlag{
	Name:  "password",
	Usage: "（reset 专用）自定义管理员密码，留空则随机生成或保持原值；至少 8 位，注意清理 shell 历史",
}

var AdminEntranceFlag = &cli.StringFlag{
	Name:  "entrance",
	Usage: "（reset 专用）自定义后台管理入口，留空则随机生成；必须以 / 开头，总长度 8-18 位",
}
