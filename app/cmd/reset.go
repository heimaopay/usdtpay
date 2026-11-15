package cmd

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/bepusdt/app/task"
	"golang.org/x/crypto/bcrypt"
)

// randomHex 从 crypto/rand 取 n 字节密码学安全随机数，返回 2n 位十六进制字符串。
// 不使用 time.Now()/MD5 之类可预测或可枚举的种子。
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {

		return "", fmt.Errorf("生成随机数失败: %w", err)
	}

	return hex.EncodeToString(b), nil
}

// validAdminUsername 管理员账号格式：3-32 位字母、数字、下划线。
func validAdminUsername(s string) bool {
	if len(s) < 3 || len(s) > 32 {

		return false
	}
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' {

			return false
		}
	}

	return true
}

// validAdminEntrance 后台入口格式：必须以 / 开头，总长度 8-18 位，仅允许字母数字。
func validAdminEntrance(s string) bool {
	if !strings.HasPrefix(s, "/") {

		return false
	}
	body := strings.TrimPrefix(s, "/")
	if len(body) < 7 || len(body) > 17 {

		return false
	}
	for _, c := range body {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {

			return false
		}
	}

	return true
}

// writeCredentialFile 把一次性凭据写入权限 0600 的独立文件。
// 明文绝不打印到 stdout：终端输出会被 docker logs、k8s 日志采集等长期留存。
func writeCredentialFile(username, password, entrance string) (string, error) {
	f, err := os.CreateTemp(".", "bepusdt-reset-*.txt")
	if err != nil {
		// 工作目录可能只读（容器场景），退回系统临时目录
		f, err = os.CreateTemp("", "bepusdt-reset-*.txt")
		if err != nil {

			return "", fmt.Errorf("创建凭据文件失败: %w", err)
		}
	}
	name := f.Name()

	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(name)

		return "", fmt.Errorf("设置凭据文件权限失败: %w", err)
	}

	// 未修改的项标注清楚，避免误读为“被清空了”
	show := func(v string) string {
		if strings.TrimSpace(v) == "" {

			return "（未修改，保持原值）"
		}

		return v
	}

	// 明文只落在这个一次性文件里，不经过终端
	if _, err := fmt.Fprintf(f, "管理员账号：%s\n管理员密码：%s\n后台管理入口：%s\n", show(username), show(password), show(entrance)); err != nil {
		_ = f.Close()
		_ = os.Remove(name)

		return "", fmt.Errorf("写入凭据文件失败: %w", err)
	}

	if err := f.Close(); err != nil {
		_ = os.Remove(name)

		return "", fmt.Errorf("关闭凭据文件失败: %w", err)
	}

	path, err := filepath.Abs(name)
	if err != nil {

		return "", fmt.Errorf("获取凭据文件路径失败: %w", err)
	}

	return path, nil
}

var Reset = &cli.Command{
	Name:  "reset",
	Usage: "重置账号密码登录入口（不带参数时三项全部随机生成；带参数时只改指定项，密码留空则保持不变）",
	Flags: []cli.Flag{SQLiteFlag, PostgresDSNFlag, AdminUsernameFlag, AdminPasswordFlag, AdminEntranceFlag},
	Before: func(ctx context.Context, c *cli.Command) (context.Context, error) {
		sqlite := c.String("sqlite")
		postgres := c.String("postgres")
		if err := model.Init(sqlite, postgres); err != nil {
			return ctx, fmt.Errorf("数据库初始化失败 %w", err)
		}

		return ctx, task.Init()
	},
	After: func(ctx context.Context, c *cli.Command) error {
		model.Close()

		return nil
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		flagUsername := strings.TrimSpace(cmd.String("username"))
		flagPassword := cmd.String("password")
		flagEntrance := strings.TrimSpace(cmd.String("entrance"))
		// 任一参数非空即视为“定向修改”，未指定的项保持原值
		custom := flagUsername != "" || flagPassword != "" || flagEntrance != ""

		// 账号：自定义则校验格式，否则（全随机模式）随机生成
		username := flagUsername
		if username == "" && !custom {
			var err error
			if username, err = randomHex(8); err != nil {

				return err
			}
		}
		if username != "" && !validAdminUsername(username) {

			return fmt.Errorf("账号格式不合法：仅允许 3-32 位字母、数字、下划线")
		}

		// 密码：自定义则校验长度，全随机模式随机生成，定向修改模式下未指定则保持不变
		password := flagPassword
		if password == "" && !custom {
			var err error
			if password, err = randomHex(24); err != nil {

				return err
			}
		}
		if password != "" && len(password) < 8 {

			return fmt.Errorf("密码长度不能少于 8 位")
		}

		// 入口：自定义则校验格式，全随机模式随机生成
		entrance := flagEntrance
		if entrance == "" && !custom {
			var err error
			if entrance, err = randomHex(12); err != nil {

				return err
			}
			entrance = "/" + entrance
		}
		if entrance != "" && !validAdminEntrance(entrance) {

			return fmt.Errorf("入口格式不合法：必须以 / 开头，总长度 8-18 位，仅允许字母数字")
		}

		// 逐个独立取随机数、独立写入；任一失败立即报错，绝不回显“重置成功”
		type kv struct {
			key model.ConfKey
			val string
		}
		items := make([]kv, 0, 3)
		if username != "" {
			items = append(items, kv{model.AdminUsername, username})
		}
		if password != "" {
			encrypt, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {

				return fmt.Errorf("生成密码哈希失败: %w", err)
			}
			items = append(items, kv{model.AdminPassword, string(encrypt)})
		}
		if entrance != "" {
			items = append(items, kv{model.AdminSecure, entrance})
		}

		if len(items) == 0 {

			return fmt.Errorf("没有任何需要修改的配置项")
		}

		for _, item := range items {
			if err := model.SetK(item.key, item.val); err != nil {

				return fmt.Errorf("重置管理员凭据失败: %w", err)
			}
		}

		path, err := writeCredentialFile(username, password, entrance)
		if err != nil {

			return err
		}

		fmt.Println("重置成功，变更的账号、密码与后台入口见凭据文件。")
		fmt.Printf("凭据文件（权限 0600）：%s\n", path)
		fmt.Println("请立即读取并妥善保存，随后删除该文件；文件内含明文密码，切勿提交到版本库。")
		fmt.Println("提示：运行中的服务需要重启后才会加载新配置（docker restart 容器名）。")

		return nil
	},
}
