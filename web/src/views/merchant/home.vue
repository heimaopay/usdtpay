<!--
  商户端工作台页面：展示今日订单数、今日交易额、成功率与当前商户号等经营指标，
  并提供「查看订单」「API 对接设置」快捷入口。
  版权归属：heimaopay
-->
<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-row :gutter="16" style="margin-bottom: 20px;">
        <a-col :span="6">
          <a-card :bordered="false" class="dashboard-card">
            <div class="card-title">今日订单数</div>
            <div class="card-value">{{ stats.todayOrders }}</div>
          </a-card>
        </a-col>
        <a-col :span="6">
          <a-card :bordered="false" class="dashboard-card">
            <div class="card-title">今日交易额 (USDT)</div>
            <div class="card-value">{{ stats.todayAmount }}</div>
          </a-card>
        </a-col>
        <a-col :span="6">
          <a-card :bordered="false" class="dashboard-card">
            <div class="card-title">成功率</div>
            <div class="card-value">{{ stats.successRate }}%</div>
          </a-card>
        </a-col>
        <a-col :span="6">
          <a-card :bordered="false" class="dashboard-card">
            <div class="card-title">当前商户号</div>
            <div class="card-value" style="font-size: 18px;">{{ stats.mchNo }}</div>
          </a-card>
        </a-col>
      </a-row>
      
      <a-card title="快捷操作">
        <a-space>
          <a-button type="primary" @click="router.push('/merchant/order')">查看订单</a-button>
          <a-button type="primary" status="success" @click="router.push('/merchant/api')">API对接设置</a-button>
        </a-space>
      </a-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { useRouter } from "vue-router";
import axios from "axios";

const router = useRouter();

const stats = ref({
  todayOrders: 0,
  todayAmount: "0.00",
  successRate: "0.00",
  mchNo: "-"
});

// 获取当前登录商户信息，回填「当前商户号」字段
const fetchInfo = async () => {
  try {
    const res = await axios.get("/api/merchant/auth/info");
    if (res.data.code === 200) {
      stats.value.mchNo = res.data.data.mch_no;
    }
  } catch (e) {
    console.error(e);
  }
};

onMounted(() => {
  fetchInfo();
});
</script>

<style scoped>
.snow-page { padding: 20px; }
.dashboard-card {
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.05);
}
.card-title { color: #666; font-size: 14px; margin-bottom: 10px; }
.card-value { font-size: 24px; font-weight: bold; color: #333; }
</style>
