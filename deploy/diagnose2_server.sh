#!/usr/bin/env bash
# 只读诊断第2步：容器重建参数 + https 实测 + git 状态。零变更。
export LANG=C.UTF-8

echo "===== [A] nginx 完整配置 ====="
cat /etc/nginx/conf.d/bepusdt.conf

echo ""
echo "===== [B] https 实测（带 Host/SNI） ====="
curl -sk -o /dev/null -w "root: %{http_code} redirect->%{redirect_url}\n" --resolve usdt.heimaopay.top:443:127.0.0.1 https://usdt.heimaopay.top/
curl -sk -o /dev/null -w "secure: %{http_code}\n" --resolve usdt.heimaopay.top:443:127.0.0.1 https://usdt.heimaopay.top/secure
curl -sk -X POST -H "Content-Type: application/json" -d "{}" -w "\napi: %{http_code}\n" --resolve usdt.heimaopay.top:443:127.0.0.1 https://usdt.heimaopay.top/api/pay/orderQuery

echo ""
echo "===== [C] 容器完整重建参数（镜像/启动命令/端口/挂载/环境变量/重启策略） ====="
docker inspect bepusdt --format 'Image: {{.Config.Image}}
Cmd: {{.Config.Cmd}}
Entrypoint: {{.Config.Entrypoint}}
Ports: {{.HostConfig.PortBindings}}
RestartPolicy: {{.HostConfig.RestartPolicy.Name}}
Binds: {{.HostConfig.Binds}}
Mounts: {{range .Mounts}}{{.Type}}:{{.Source}}->{{.Destination}} {{end}}
Env: {{range .Config.Env}}{{.}} | {{end}}'

echo ""
echo "===== [D] 服务器克隆 git 状态 ====="
cd /root/usdtpay && git log --oneline -3 && git status --short | head -10 && git remote -v && git branch

echo ""
echo "===== [E] dockerfile 内容（确认构建方式） ====="
cat /root/usdtpay/dockerfile 2>/dev/null || echo "(dockerfile 不存在)"

echo ""
echo "===== [F] /opt/bepusdt 数据目录与容器的对应关系（DB 在哪个挂载里） ====="
ls -la /opt/bepusdt/ | head -12

echo ""
echo "===== [G] 本机可访问性快测（重建后 8081 试跑用） ====="
docker network ls | head -5
