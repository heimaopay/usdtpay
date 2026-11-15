#!/usr/bin/env bash
# ============================================================
# BEpusdt 服务器只读诊断脚本
# 用法（本地 PowerShell 执行）：
#   ssh heimao "bash -s" < deploy/diagnose_server.sh
# 红线：全程只读——不重启服务、不写任何文件、不改任何配置、不删除任何东西
# ============================================================
set +e
export LANG=C.UTF-8

echo "========== [1] 系统信息 =========="
hostname
uname -a
uptime

echo ""
echo "========== [2] 部署方式识别 =========="
echo "--- systemd 服务（bepusdt/usdtpay 相关） ---"
systemctl list-units --type=service --all 2>/dev/null | grep -Ei 'bepusdt|usdtpay|usdt' || echo "(无匹配 systemd 服务)"
echo "--- docker 容器 ---"
if command -v docker >/dev/null 2>&1; then
  docker ps -a 2>/dev/null | head -20 || echo "(docker 无权限或未运行)"
else
  echo "(未安装 docker)"
fi
echo "--- 相关进程 ---"
ps aux 2>/dev/null | grep -Ei 'bepusdt|usdtpay' | grep -v grep || echo "(无 bepusdt/usdtpay 进程)"
echo "--- 宝塔/1Panel ---"
ls -d /www/server/panel 2>/dev/null && echo "(检测到宝塔面板)" || true
ls -d /opt/1panel 2>/dev/null && echo "(检测到 1Panel)" || true

echo ""
echo "========== [3] 监听端口 =========="
(ss -tlnp 2>/dev/null || netstat -tlnp 2>/dev/null) | head -30

echo ""
echo "========== [4] 部署目录探测 =========="
for d in /opt/bepusdt /opt/usdtpay /root/bepusdt /root/usdtpay /www/wwwroot/bepusdt /www/wwwroot/usdtpay /home/bepusdt /srv/bepusdt; do
  if [ -d "$d" ]; then
    echo ">>> 存在目录: $d"
    ls -lah "$d" 2>/dev/null | head -20
  fi
done
echo "--- 全盘查找 bepusdt/usdtpay 相关文件（限4层深度） ---"
find / -maxdepth 4 \( -iname 'bepusdt*' -o -iname 'usdtpay*' \) -not -path '/proc/*' -not -path '/sys/*' 2>/dev/null | head -20

echo ""
echo "========== [5] 本机服务实测（绕过 Cloudflare 直连） =========="
echo "--- 根路径跳转核验（期望 301/302 → github.com/heimaopay/usdtpay） ---"
for port in 80 443 8000 8080 9000; do
  code=$(curl -s -o /dev/null -m 3 -w '%{http_code}' "http://127.0.0.1:$port/" 2>/dev/null)
  [ "$code" != "000" ] && echo "127.0.0.1:$port / -> HTTP $code"
done
echo "--- /secure 页面与静态资源实测 ---"
for url in "http://127.0.0.1/secure" "http://127.0.0.1/api/pay/orderQuery"; do
  echo "== $url =="
  curl -s -o /dev/null -m 5 -w 'HTTP %{http_code}  耗时:%{time_total}s\n' "$url" 2>/dev/null
done

echo ""
echo "========== [6] API 实测（应返回 JSON） =========="
curl -s -m 5 -X POST -H 'Content-Type: application/json' -d '{}' http://127.0.0.1/api/pay/orderQuery 2>/dev/null | head -c 300
echo ""

echo ""
echo "========== [7] 服务状态与日志尾部（只读） =========="
systemctl status bepusdt --no-pager 2>/dev/null | head -15
systemctl status usdtpay --no-pager 2>/dev/null | head -15
journalctl -u bepusdt -n 30 --no-pager 2>/dev/null | tail -30
journalctl -u usdtpay -n 30 --no-pager 2>/dev/null | tail -30
if command -v docker >/dev/null 2>&1; then
  docker ps --format '{{.Names}}' 2>/dev/null | while read -r n; do
    echo "--- docker logs: $n (尾部30行) ---"
    docker logs --tail 30 "$n" 2>&1 | tail -30
  done
fi

echo ""
echo "========== [8] nginx/caddy 反代配置（只读打印） =========="
grep -rn -i "usdt\|heimaopay\|proxy_pass\|/secure" \
  /etc/nginx/sites-enabled/ /etc/nginx/conf.d/ /etc/nginx/nginx.conf \
  /www/server/panel/vhost/nginx/ /etc/caddy/ 2>/dev/null | head -40

echo ""
echo "========== 诊断结束（全程只读，未做任何变更） =========="
