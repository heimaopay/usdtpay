<template>
  <div class="doc-container">
    <div class="welcome-banner">
      <div class="banner-icon">✨</div>
      <div class="banner-content">
        <h2>heimaopay 纯 U 直连支付网关</h2>
        <p>本系统已彻底剥离所有第三方中间商。资金点对点直达您的 TRC20 钱包，系统仅负责自动监听链上数据并触发业务回调。</p>
        <a-button type="primary" size="small" style="margin-top: 12px;" href="https://github.com/heimaopay/usdtpay/blob/main/docs/商户后台及对接操作手册.md" target="_blank">查看完整对接手册</a-button>
      </div>
    </div>

    <a-row :gutter="24">
      <a-col :span="12">
        <a-card title="🚀 快速开始 (必做)" :bordered="false" class="custom-card">
          <div class="step-item">
            <span class="step-num">1</span>
            <div>
              <strong>配置收款钱包</strong>
              <p>进入【商户管理】，填入您的 <a-tag color="red">TRC20 地址</a-tag>。资金将直接进这里。</p>
            </div>
          </div>
          <div class="step-item">
            <span class="step-num">2</span>
            <div>
              <strong>纯 U 模式避坑</strong>
              <p>商户配置中，<a-tag color="orange">产品ID</a-tag> 必须留空，<a-tag color="orange">上游通道</a-tag> 必须选“未绑定”。</p>
            </div>
          </div>
          <div class="step-item">
            <span class="step-num">3</span>
            <div>
              <strong>配置回调地址</strong>
              <p>在商户配置中填入发卡网的接收接口，收到 U 后系统会自动通知发货。</p>
            </div>
          </div>
        </a-card>
      </a-col>

      <a-col :span="12">
        <a-card title="📈 汇率与 C2C" :bordered="false" class="custom-card">
          <p style="color: #666; margin-bottom: 15px;">系统支持获取欧意 (OKX) 和币安 (Binance) 的 C2C 实时汇率。</p>
          <ul style="padding-left: 20px; color: #333; line-height: 2;">
            <li>前往左侧 <strong>【汇率监控】</strong> 页面。</li>
            <li>勾选所需的交易所，并设置对应的 <strong>支付方式</strong>。</li>
            <li>您可以自由设置 <strong>档位 (1-5档)</strong>，数字越小汇率越优。</li>
            <li>点击保存，系统将按设定自动同步。</li>
          </ul>
          <div class="alert-box">
            💡 提示：如果查块速度慢，请在系统设置中配置 <strong>TronGrid API Key</strong>。
          </div>
        </a-card>
      </a-col>
    </a-row>

    <a-card title="🔌 业务系统对接 (易支付/API)" :bordered="false" class="custom-card" style="margin-top: 24px;">
      <a-table :data="apiData" :pagination="false" size="middle">
        <template #columns>
          <a-table-column title="配置项" data-index="key" :width="200">
            <template #cell="{ record }">
              <span style="font-weight: bold; color: #1d4ed8;">{{ record.key }}</span>
            </template>
          </a-table-column>
          <a-table-column title="填写内容" data-index="value">
            <template #cell="{ record }">
              <span style="font-family: monospace; background: #f1f5f9; padding: 2px 6px; border-radius: 4px;">{{ record.value }}</span>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </a-card>
  </div>
</template>

<script setup lang="ts">
const apiData = [
  { key: '支付网关', value: 'https://usdt.heimaopay.top/api/pay/unifiedOrder' },
  { key: '商户ID (PID)', value: '前往后台 [系统管理 -> 支付密钥] 获取' },
  { key: '商户密钥 (Secret)', value: '同上页面获取' },
  { key: '支付类型', value: 'USDT-TRC20' },
  { key: '通知地址 (Notify)', value: 'https://你的业务域名/api/notify' }
]
</script>

<style scoped>
.doc-container { padding: 24px; background-color: #f8fafc; min-height: 100%; }
.welcome-banner { display: flex; align-items: center; background: linear-gradient(135deg, #eff6ff 0%, #e0e7ff 100%); border: 1px solid #bfdbfe; border-radius: 12px; padding: 24px; margin-bottom: 24px; box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05); }
.banner-icon { font-size: 40px; margin-right: 20px; }
.banner-content h2 { margin: 0 0 8px 0; color: #1e3a8a; font-size: 24px; }
.banner-content p { margin: 0; color: #3b82f6; font-size: 15px; }
.custom-card { border-radius: 12px; box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05); }
.step-item { display: flex; margin-bottom: 20px; }
.step-item:last-child { margin-bottom: 0; }
.step-num { display: flex; align-items: center; justify-content: center; width: 24px; height: 24px; background-color: #3b82f6; color: white; border-radius: 50%; font-weight: bold; font-size: 14px; margin-right: 12px; flex-shrink: 0; }
.step-item strong { display: block; color: #1e293b; margin-bottom: 4px; }
.step-item p { margin: 0; color: #64748b; font-size: 13px; line-height: 1.5; }
.alert-box { margin-top: 15px; background-color: #fffbeb; border-left: 4px solid #f59e0b; padding: 12px; border-radius: 4px; color: #92400e; font-size: 13px; }
</style>