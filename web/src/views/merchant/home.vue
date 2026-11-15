<!--
  商户端工作台：今日经营指标、快捷入口与最近订单。
  数据来自 /api/merchant/order/stats 与 /api/merchant/order/list（均按会话身份过滤）。
  版权归属：heimaopay
-->
<template>
  <merchant-shell active="home">
    <div class="hero">
      <div class="hero-text">
        <h2>工作台</h2>
        <p>资金点对点直达您的钱包，系统仅负责链上监听与回调通知。</p>
      </div>
      <div class="hero-actions">
        <a-button type="primary" @click="router.push('/merchant/order')">查看订单</a-button>
        <a-button @click="router.push('/merchant/api')">对接设置</a-button>
      </div>
    </div>

    <a-row :gutter="16" class="stat-row">
      <a-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-label">今日订单数</div>
          <div class="stat-value">{{ stats.today_orders }}</div>
          <div class="stat-foot">累计 {{ stats.total_orders }} 笔</div>
        </div>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-label">今日成交额 (USDT)</div>
          <div class="stat-value">{{ stats.today_amount }}</div>
          <div class="stat-foot">累计 {{ stats.total_amount }} USDT</div>
        </div>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-label">今日成功率</div>
          <div class="stat-value">{{ stats.success_rate }}%</div>
          <div class="stat-foot">成功订单 / 今日订单</div>
        </div>
      </a-col>
      <a-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-label">当前商户号</div>
          <div class="stat-value mono">{{ stats.mch_no || "-" }}</div>
          <div class="stat-foot">{{ stats.username || "" }}</div>
        </div>
      </a-col>
    </a-row>

    <a-card class="panel" :bordered="false" title="最近订单">
      <template #extra>
        <a-link @click="router.push('/merchant/order')">全部订单 →</a-link>
      </template>

      <a-table
        row-key="id"
        :loading="loading"
        :columns="columns"
        :data="recent"
        :pagination="false"
        :scroll="{ x: 720 }"
      >
        <template #status="{ record }">
          <a-tag :color="statusColor(record.status)">{{ statusText(record.status) }}</a-tag>
        </template>
        <template #empty>
          <div class="empty">暂无订单，创建订单后可在此查看</div>
        </template>
      </a-table>
    </a-card>
  </merchant-shell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import merchantRequest from "@/api/merchant";
import MerchantShell from "./components/shell.vue";

const router = useRouter();
const loading = ref(false);
const recent = ref<any[]>([]);

const stats = reactive({
  today_orders: 0,
  today_amount: "0.00",
  success_rate: "0.00",
  total_orders: 0,
  total_amount: "0.00",
  mch_no: "",
  username: ""
});

const columns = [
  { title: "平台订单号", dataIndex: "trade_id", width: 220, ellipsis: true },
  { title: "商户订单号", dataIndex: "order_id", width: 160, ellipsis: true },
  { title: "金额 (USDT)", dataIndex: "amount", width: 130 },
  { title: "法币金额", dataIndex: "money", width: 110 },
  { title: "状态", slotName: "status", width: 110 },
  { title: "创建时间", dataIndex: "created_at", width: 180 }
];

const statusText = (s: number) =>
  ({ 1: "等待支付", 2: "交易成功", 3: "订单过期", 4: "已取消", 5: "确认中", 6: "确认失败" } as any)[s] || "未知";

const statusColor = (s: number) =>
  ({ 1: "orange", 2: "green", 3: "gray", 4: "red", 5: "blue", 6: "red" } as any)[s] || "gray";

const fetchStats = async () => {
  try {
    const { data } = await merchantRequest.get("/api/merchant/order/stats");
    Object.assign(stats, data?.data || {});
  } catch (e) {
    // 拦截器已提示
  }
};

const fetchRecent = async () => {
  loading.value = true;
  try {
    const { data } = await merchantRequest.get("/api/merchant/order/list?page=1&page_size=5");
    recent.value = data?.data?.list || [];
  } catch (e) {
    // 拦截器已提示
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  fetchStats();
  fetchRecent();
});
</script>

<style scoped>
.hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 22px 24px;
  margin-bottom: 16px;
  background: linear-gradient(120deg, #1b3a8f 0%, #165dff 55%, #4d7cff 100%);
  border-radius: 14px;
  box-shadow: 0 8px 24px rgba(22, 93, 255, 0.22);
}

.hero-text h2 {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 600;
  color: #fff;
}

.hero-text p {
  margin: 0;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.82);
}

.hero-actions {
  display: flex;
  gap: 10px;
}

.stat-row {
  margin-bottom: 16px;
}

.stat-row :deep(.arco-col) {
  margin-bottom: 16px;
}

.stat-card {
  padding: 18px 20px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(23, 43, 99, 0.05);
}

.stat-label {
  margin-bottom: 10px;
  font-size: 13px;
  color: #86909c;
}

.stat-value {
  font-size: 26px;
  font-weight: 600;
  line-height: 1.2;
  color: #1f2430;
}

.stat-value.mono {
  font-family: ui-monospace, Consolas, monospace;
  font-size: 20px;
}

.stat-foot {
  margin-top: 8px;
  font-size: 12px;
  color: #a5adba;
}

.panel {
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(23, 43, 99, 0.05);
}

.empty {
  padding: 24px 0;
  color: #a5adba;
}
</style>
