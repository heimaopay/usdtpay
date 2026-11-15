package static

import "embed"

// Secure 内嵌后台管理前端产物。
// all: 前缀保证即使目录里存在以 . 或 _ 开头的文件也会一并嵌入，且目录匹配会递归包含
// 整个子树：secure/secure.html（后台入口）+ secure/assets/**（js/css/svg/ttf 等静态资源）。
// 不能用 "secure/*"：该模式在仅有 .gitignore、尚未执行前端构建的全新检出目录里会
// 直接编译失败（隐藏文件默认被排除），导致 go build 无法通过。
//
//go:embed all:secure
var Secure embed.FS

// Payment 内嵌支付中间页：payment/views/*.html 模板 + payment/assets/** 静态资源。
//
//go:embed all:payment
var Payment embed.FS

// Checkout 内嵌收银台模板（运行时优先使用磁盘上的 static/checkout 目录以便热更新）。
//
//go:embed all:checkout
var Checkout embed.FS

// Docs 内嵌对外文档（目前为商户/对接操作手册 docs/manual.md）。
// 项目仓库是私有的，直接把 GitHub 链接发给商户会得到 404，
// 因此手册随二进制一起分发，由 /manual 路由对外输出。
//
//go:embed all:docs
var Docs embed.FS
