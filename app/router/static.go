package router

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yuin/goldmark"
	"github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/bepusdt/static"
)

func staticInit(e *gin.Engine) {
	tmpl := template.New("default")

	// 后台入口与静态资源必须来自同一次前端构建，缺任何一个都会表现为后台 404/白屏。
	if _, err := fs.Stat(static.Secure, "secure/secure.html"); err != nil {
		panic(fmt.Sprintf("内嵌后台入口 secure/secure.html 缺失，请先执行 cd web && npm run build：%v", err))
	}
	if _, err := fs.Stat(static.Secure, "secure/assets"); err != nil {
		panic(fmt.Sprintf("内嵌后台资源 secure/assets 缺失，请先执行 cd web && npm run build：%v", err))
	}

	template.Must(tmpl.ParseFS(static.Secure, "secure/secure.html"))
	template.Must(tmpl.ParseFS(static.Payment, "payment/views/*.html"))

	checkoutFS, checkoutRoot, checkoutSourceDesc := checkoutSource()
	log.Info("当前使用", checkoutSourceDesc)

	// 注册收银台模板和静态资源
	entries, err := fs.ReadDir(checkoutFS, checkoutRoot)
	if err != nil {
		panic(errors.New(fmt.Sprintf("收银台模板读取异常：%v", err)))
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		dir := path.Join(checkoutRoot, name)
		checkout, err := readCheckoutInfoFromFS(checkoutFS, dir)
		if err != nil {
			panic(err)
		}

		if registerTemplatesFromFS(tmpl, checkoutFS, dir, name) {
			model.RegisterCheckout(name, checkout)
			log.Info("前台收银模板注册成功：", name)
		}

		registerAssetsFromFS(e, checkoutFS, dir, "/checkout/"+name+"/assets")
	}

	e.SetHTMLTemplate(tmpl)
	e.StaticFS("/payment/assets", http.FS(subFS(static.Payment, "payment/assets")))
	e.StaticFS("/secure/assets", http.FS(subFS(static.Secure, "secure/assets")))

	// 对接手册：随二进制内嵌分发。项目仓库为私有，直接给商户 GitHub 链接会 404，
	// 因此由服务端把 Markdown 渲染成带样式的 HTML 直接输出。
	manualHTML, manualErr := renderManual()
	if manualErr != nil {
		log.Error("对接手册渲染失败：", manualErr.Error())
	}
	e.GET("/manual", func(ctx *gin.Context) {
		if manualErr != nil {
			ctx.String(http.StatusInternalServerError, "对接手册暂不可用")

			return
		}

		ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(manualHTML))
	})
}

// renderManual 读取内嵌的对接手册 Markdown 并渲染为完整 HTML 页面。
// 只在启动时渲染一次，请求时直接返回内存中的页面。
func renderManual() (string, error) {
	md, err := fs.ReadFile(static.Docs, "docs/manual.md")
	if err != nil {

		return "", err
	}

	var body bytes.Buffer
	if err := goldmark.Convert(md, &body); err != nil {

		return "", err
	}

	return manualTemplate + body.String() + manualTemplateTail, nil
}

const manualTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>heimaopay 商户后台及对接操作手册</title>
<style>
  :root { color-scheme: light; }
  * { box-sizing: border-box; }
  body { margin: 0; padding: 0 16px 64px; background: #f5f7fb; color: #1f2430;
         font: 15px/1.75 -apple-system, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; }
  .wrap { max-width: 920px; margin: 0 auto; }
  header { padding: 28px 0 8px; }
  header .brand { display: inline-flex; align-items: center; gap: 10px; font-weight: 700; font-size: 15px; color: #165dff; }
  header .brand i { width: 10px; height: 10px; border-radius: 3px; background: #165dff; display: inline-block; }
  .card { background: #fff; border-radius: 14px; padding: 8px 32px 32px;
          box-shadow: 0 6px 24px rgba(23, 43, 99, .07); margin-top: 12px; }
  h1 { font-size: 26px; margin: 24px 0 8px; }
  h2 { font-size: 20px; margin: 32px 0 12px; padding-bottom: 8px; border-bottom: 1px solid #eef1f6; }
  h3 { font-size: 16px; margin: 24px 0 8px; }
  p { margin: 10px 0; }
  a { color: #165dff; }
  code { background: #f2f4f8; padding: 2px 6px; border-radius: 5px; font-size: 13px;
         font-family: ui-monospace, SFMono-Regular, Consolas, monospace; }
  pre { background: #0f172a; color: #e2e8f0; padding: 16px 18px; border-radius: 10px; overflow-x: auto; }
  pre code { background: none; color: inherit; padding: 0; font-size: 13px; }
  table { width: 100%; border-collapse: collapse; margin: 16px 0; font-size: 14px; }
  th, td { border: 1px solid #e6eaf2; padding: 9px 12px; text-align: left; vertical-align: top; }
  th { background: #f7f9fd; font-weight: 600; }
  tr:nth-child(even) td { background: #fcfdff; }
  blockquote { margin: 16px 0; padding: 10px 16px; border-left: 4px solid #165dff;
               background: #f2f7ff; border-radius: 0 8px 8px 0; color: #33415c; }
  ul, ol { padding-left: 22px; }
  hr { border: none; border-top: 1px solid #eef1f6; margin: 28px 0; }
  footer { margin-top: 20px; text-align: center; color: #8a93a6; font-size: 12px; }
</style>
</head>
<body>
<div class="wrap">
  <header><span class="brand"><i></i> heimaopay 支付网关</span></header>
  <div class="card">`

const manualTemplateTail = `
  </div>
  <footer>heimaopay 纯 U 直连支付网关 · 商户对接文档</footer>
</div>
</body>
</html>`

func checkoutSource() (fs.FS, string, string) {
	const externalStaticDir = "static"
	const checkoutRoot = "checkout"
	const externalCheckoutDir = externalStaticDir + "/" + checkoutRoot

	if info, err := os.Stat(externalCheckoutDir); err == nil && info.IsDir() {
		return os.DirFS(externalStaticDir), checkoutRoot, "外部收银台模板目录：" + externalCheckoutDir
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return static.Checkout, checkoutRoot, "内嵌收银台模板（外部目录读取失败：" + err.Error() + "）"
	}

	return static.Checkout, checkoutRoot, "内嵌收银台模板"
}

func readCheckoutInfoFromFS(src fs.FS, baseDir string) (model.Checkout, error) {
	infoPath := path.Join(baseDir, "checkout.json")
	data, err := fs.ReadFile(src, infoPath)
	if err != nil {
		return model.Checkout{}, fmt.Errorf("checkout.json 不存在或读取失败: %w", err)
	}

	var checkout model.Checkout
	if err := json.Unmarshal(data, &checkout); err != nil {
		return model.Checkout{}, fmt.Errorf("解析 checkout.json 失败: %w", err)
	}

	return checkout, nil
}

func registerTemplatesFromFS(tmpl *template.Template, src fs.FS, baseDir, namePrefix string) bool {
	viewsDir := path.Join(baseDir, "views")
	files, err := fs.ReadDir(src, viewsDir)
	if err != nil {
		log.Error("读取模板目录失败：", err.Error())
		return false
	}

	registered := false
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".html") {
			continue
		}

		content, rErr := fs.ReadFile(src, path.Join(viewsDir, f.Name()))
		if rErr != nil {
			log.Error("读取模板文件失败：", rErr.Error())
			continue
		}

		name := f.Name()
		if namePrefix != "" {
			name = namePrefix + "/" + name
		}

		if _, pErr := tmpl.New(name).Parse(string(content)); pErr != nil {
			log.Error("解析模板失败：", pErr.Error())
			continue
		}

		registered = true
	}

	return registered
}

func registerAssetsFromFS(e *gin.Engine, src fs.FS, baseDir, routePath string) {
	assetsDir := path.Join(baseDir, "assets")
	if _, err := fs.Stat(src, assetsDir); err != nil {
		return
	}

	e.StaticFS(routePath, http.FS(subFS(src, assetsDir)))
}

func subFS(src fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(src, dir)
	if err != nil {
		panic(fmt.Sprintf("内嵌静态资源目录 %s 无效：%v", dir, err))
	}

	return sub
}
