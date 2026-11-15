#!/usr/bin/env bash
# 部署预验证：构建新镜像 + 8081 无状态验证。不碰 8080、不碰现有 bepusdt 容器、不挂数据库。
export LANG=C.UTF-8
set -e
cd /root/usdtpay

echo "===== [1] build image: bepusdt-heimao:fix-20261115 ====="
docker build -t bepusdt-heimao:fix-20261115 . 2>&1 | tail -15

echo ""
echo "===== [2] run temp container on 8081 ====="
docker rm -f bepusdt-test 2>/dev/null || true
docker run -d --name bepusdt-test -p 127.0.0.1:8081:8080 bepusdt-heimao:fix-20261115
sleep 3
docker ps --filter name=bepusdt-test --format "{{.Names}} | {{.Status}}"

echo ""
echo "===== [3] precheck ====="
curl -s -o /dev/null -w "secure: %{http_code}\n" http://127.0.0.1:8081/secure
curl -s http://127.0.0.1:8081/secure | grep -oE "/secure/assets/js/index-[A-Za-z0-9_-]+\.js" | head -3
curl -s -o /dev/null -w "root: %{http_code} -> %{redirect_url}\n" http://127.0.0.1:8081/
curl -s -X POST -H "Content-Type: application/json" -d "{}" http://127.0.0.1:8081/api/pay/orderQuery | head -c 200; echo

echo ""
echo "===== [4] cleanup temp container ====="
docker rm -f bepusdt-test
echo "===== done. live bepusdt container untouched. ====="
