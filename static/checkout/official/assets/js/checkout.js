<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>heimaopay 安全支付</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: -apple-system, sans-serif; }
        body { background: #f3f4f6; color: #0f172a; min-height: 100vh; display: flex; flex-direction: column; align-items: center; }
        .app-container { width: 100%; max-width: 480px; background: #fff; min-height: 100vh; display: flex; flex-direction: column; }
        .head { padding: 20px 16px; display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #eef2f7; }
        .brand { display: flex; align-items: center; gap: 10px; }
        .usdt-ico { width: 38px; height: 38px; border-radius: 50%; background: #26A17B; display: flex; justify-content: center; align-items: center; }
        .usdt-ico svg { width: 60%; height: 60%; fill: #fff; }
        .brand-txt h2 { font-size: 16px; font-weight: 800; }
        .brand-txt p { font-size: 12px; color: #ca8a04; font-weight: 600; }
        .amount-box { text-align: center; padding: 30px 16px; }
        .amount-val { font-size: 32px; font-weight: 800; color: #0f172a; }
        .amount-usd { font-size: 14px; color: #64748b; margin-top: 4px; }
        .address-box { margin: 0 16px 20px; background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 10px; padding: 12px; }
        .addr-label { font-size: 12px; color: #64748b; margin-bottom: 8px; display: flex; justify-content: space-between; }
        .addr-text { font-family: monospace; font-size: 14px; word-break: break-all; font-weight: 600; }
        .qr-wrap { margin: 0 auto 20px; border: 1px solid #e2e8f0; padding: 10px; border-radius: 12px; width: 200px; }
        .qr-wrap img { width: 100%; height: auto; display: block; }
        .warn { margin: 0 16px 20px; background: #fef2f2; border-left: 4px solid #ef4444; padding: 12px; border-radius: 6px; font-size: 13px; color: #b91c1c; font-weight: 600; }
        .foot { margin-top: auto; padding: 20px; text-align: center; color: #94a3b8; font-size: 12px; }
    </style>
</head>
<body>
    <div class="app-container">
        <div class="head">
            <div class="brand">
                <div class="usdt-ico">
                    <svg viewBox="0 0 200 200"><circle cx="100" cy="100" r="100" fill="#26A17B"/><path fill="#FFFFFF" d="M112.3,86.6V67.4h40.8V37.9H46.9v29.5h40.8v19.2C43.4,88.1,16.8,93.9,16.8,101c0,7.1,26.6,12.9,70.9,14.4v61.1h35.8 v-61.1c44.2-1.5,70.8-7.3,70.8-14.4C194.2,93.9,167.6,88.1,112.3,86.6z"/></svg>
                </div>
                <div class="brand-txt">
                    <h2>heimaopay 安全支付</h2>
                    <p>纯 USDT 直连通道</p>
                </div>
            </div>
        </div>
        <div class="amount-box">
            <div class="amount-val" id="cryptoAmount">{{ .Amount }} USDT</div>
            <div class="amount-usd" id="fiatAmount">≈ {{ .FiatAmount }} CNY</div>
        </div>
        <div class="address-box">
            <div class="addr-label"><span>TRC20 收款地址</span><span style="color:#ca8a04;">TRON</span></div>
            <div class="addr-text" id="walletAddress">{{ .Address }}</div>
        </div>
        <div class="qr-wrap">
            <img src="{{ .QrCode }}" alt="USDT QR">
        </div>
        <div class="warn">⚠️ 请严格按照上方金额转账，切勿多转或少转。转账前请务必核对收款地址首尾字符。</div>
        <div class="foot">Powered by heimaopay</div>
    </div>
</body>
</html>