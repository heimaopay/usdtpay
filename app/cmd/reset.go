package cmd

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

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

	// 明文只落在这个一次性文件里，不经过终端
	if _, err := fmt.Fprintf(f, "管理员账号：%s\n管理员密码：%s\n后台管理入口：%s\n", username, password, entrance); err != nil {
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
	Usage: "忘记密码时，此命令可重置账号密码登录入口",
	Flags: []cli.Flag{SQLiteFlag, PostgresDSNFlag},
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
		// 账号、密码、入口各自独立取随机数，避免同一份种子被还原后三项全泄
		username, err := randomHex(8)
		if err != nil {

			return err
		}
		password, err := randomHex(24)
		if err != nil {

			return err
		}
		entrance, err := randomHex(12)
		if err != nil {

			return err
		}
		entrance = "/" + entrance

		encrypt, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {

			return fmt.Errorf("生成密码哈希失败: %w", err)
		}

		// 任一配置写入失败都立即报错，绝不回显“重置成功”
		for _, item := range []struct {
			key model.ConfKey
			val string
		}{
			{model.AdminSecure, entrance},
			{model.AdminUsername, username},
			{model.AdminPassword, string(encrypt)},
		} {
			if err := model.SetK(item.key, item.val); err != nil {

				return fmt.Errorf("重置管理员凭据失败: %w", err)
			}
		}

		path, err := writeCredentialFile(username, password, entrance)
		if err != nil {

			return err
		}

		fmt.Println("重置成功，新的账号、密码与后台入口已生成。")
		fmt.Printf("凭据文件（权限 0600）：%s\n", path)
		fmt.Println("请立即读取并妥善保存，随后删除该文件；文件内含明文密码，切勿提交到版本库。")

		return nil
	},
}
