<!--
  商户对接设置：展示对接所需参数与回调配置，并提供手册入口。
  说明：签名密钥（API Token）只在平台方重置时一次性展示，此处不回显，避免泄露。
  版权归属：heimaopay
-->
<template>
  <merchant-shell active="api">
    <a-row :gutter="16">
      <a-col :xs="24" :lg="14">
        <a-card class="panel" :bordered="false" title="对接参数">
          <template #extra>
            <a-link href="/manual" target="_blank">完整对接手册 →</a-link>
          </template>

          <div class="field" v-for="item in params" :key="item.label">
            <div class="field-label">{{ item.label }}</div>
            <div class="field-body">
              <span class="field-value" :class="{ mono: item.mono }">{{ item.value || "—" }}</span>
              <a-button v-if="item.value" size="mini" type="text" @click="copy(item.value)">复制</a-button>
            </div>
            <div v-if="item.tip" class="field-tip">{{ item.tip }}</div>
          </div>
        </a-card>

        <a-card class="panel" :bordered="false" title="签名规则" style="margin-top: 16px">
          <ol class="rules">
            <li>取所有非空参数（<code>sign</code> 除外），按参数名 ASCII 升序排列；</li>
            <li>拼成 <code>k1=v1&amp;k2=v2...</code> 的字符串；</li>
            <li>末尾直接拼接商户密钥（API Token），对整串计算 <code>MD5</code>；</li>
            <li>结果转小写，作为 <code>sign</code> 参数随请求提交；</li>
            <li>回调验签同理：除 <code>sign</code> 外全部参与，密钥使用同一 Token。</li>
          </ol>
          <a-alert type="warning" style="margin-top: 8px">
            商户密钥由平台方在后台重置时一次性下发，遗失请联系平台管理员重置。
          </a-alert>
        </a-card>
      </a-col>

      <a-col :xs="24" :lg="10">
        <a-card class="panel" :bordered="false" title="商户信息">
          <a-descriptions :column="1" :label-style="{ width: '96px', color: '#86909c' }">
            <a-descriptions-item label="商户名称">{{ info.name || "—" }}</a-descriptions-item>
            <a-descriptions-item label="商户号">
              <span class="mono">{{ info.mch_no || "—" }}</span>
            </a-descriptions-item>
            <a-descriptions-item label="登录账号">{{ info.username || "—" }}</a-descriptions-item>
            <a-descriptions-item label="收款钱包">
              <span class="mono break">{{ info.wallet_address || "—" }}</span>
            </a-descriptions-item>
          </a-descriptions>
        </a-card>

        <a-card class="panel" :bordered="false" title="接入流程" style="margin-top: 16px">
          <a-steps direction="vertical" :current="4" size="small">
            <a-step description="联系平台管理员开通商户并获取 API Token">开通商户</a-step>
            <a-step description="在你的服务器实现 notify 回调接收与验签">实现回调</a-step>
            <a-step description="调用 /api/pay/unifiedorder 获取支付地址">发起下单</a-step>
            <a-step description="用户在收银台完成链上转账，系统自动回调">收款到账</a-step>
          </a-steps>
        </a-card>
      </a-col>
    </a-row>
  </merchant-shell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive } from "vue";
import { Message } from "@arco-design/web-vue";
import merchantRequest from "@/api/merchant";
import MerchantShell from "./components/shell.vue";

const info = reactive<any>({
  mch_no: "",
  name: "",
  username: "",
  wallet_address: "",
  notify_url: "",
  return_url: ""
});

const origin = window.location.origin;

const params = computed(() => [
  {
    label: "支付网关 (unifiedorder)",
    value: `${origin}/api/pay/unifiedorder`,
    mono: true,
    tip: "统一下单接口，POST JSON"
  },
  {
    label: "订单查询 (orderQuery)",
    value: `${origin}/api/pay/orderQuery`,
    mono: true,
    tip: "按平台订单号或商户订单号查询"
  },
  {
    label: "商户号 (PID)",
    value: info.mch_no,
    mono: true
  },
  {
    label: "异步通知地址 (notify_url)",
    value: info.notify_url,
    mono: true,
    tip: "收款成功后，平台向该地址推送 POST 通知；需返回纯文本 success"
  },
  {
    label: "同步跳转地址 (return_url)",
    value: info.return_url,
    mono: true,
    tip: "用户支付完成后浏览器跳转的地址"
  }
]);

const copy = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text);
    Message.success("已复制");
  } catch (e) {
    Message.warning("复制失败，请手动选中复制");
  }
};

onMounted(async () => {
  try {
    const { data } = await merchantRequest.get("/api/merchant/auth/info");
    Object.assign(info, data?.data || {});
  } catch (e) {
    // 拦截器已提示
  }
});
</script>

<style scoped>
.panel {
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(23, 43, 99, 0.05);
}

.field {
  padding: 12px 0;
  border-bottom: 1px dashed #eef1f6;
}

.field:last-child {
  border-bottom: none;
}

.field-label {
  margin-bottom: 6px;
  font-size: 13px;
  color: #86909c;
}

.field-body {
  display: flex;
  align-items: center;
  gap: 8px;
}

.field-value {
  font-size: 14px;
  color: #1f2430;
  word-break: break-all;
}

.field-value.mono {
  font-family: ui-monospace, Consolas, monospace;
  font-size: 13px;
}

.field-tip {
  margin-top: 4px;
  font-size: 12px;
  color: #a5adba;
}

.rules {
  padding-left: 20px;
  margin: 0;
  font-size: 14px;
  line-height: 2;
  color: #4e5969;
}

.rules code {
  padding: 1px 6px;
  font-size: 12px;
  background: #f2f4f8;
  border-radius: 4px;
}

.mono {
  font-family: ui-monospace, Consolas, monospace;
}

.break {
  word-break: break-all;
}
</style>
