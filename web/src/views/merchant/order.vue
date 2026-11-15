<!--
  商户订单列表：按状态筛选、订单号搜索、分页。
  后端按会话身份强制过滤商户，前端不传任何商户参数。
  版权归属：heimaopay
-->
<template>
  <merchant-shell active="order">
    <a-card class="panel" :bordered="false">
      <template #title>交易订单</template>

      <div class="filters">
        <a-select v-model="filters.status" placeholder="全部状态" allow-clear style="width: 150px" @change="reload">
          <a-option :value="1">等待支付</a-option>
          <a-option :value="2">交易成功</a-option>
          <a-option :value="3">订单过期</a-option>
          <a-option :value="4">已取消</a-option>
          <a-option :value="5">确认中</a-option>
          <a-option :value="6">确认失败</a-option>
        </a-select>

        <a-input
          v-model="filters.orderId"
          placeholder="按商户订单号搜索"
          allow-clear
          style="width: 240px"
          @press-enter="reload"
        />

        <a-button type="primary" @click="reload">查询</a-button>
      </div>

      <a-table
        row-key="id"
        :loading="loading"
        :columns="columns"
        :data="data"
        :pagination="pagination"
        :scroll="{ x: 900 }"
        @page-change="onPageChange"
      >
        <template #status="{ record }">
          <a-tag :color="statusColor(record.status)">{{ statusText(record.status) }}</a-tag>
        </template>
        <template #empty>
          <div class="empty">暂无订单</div>
        </template>
      </a-table>
    </a-card>
  </merchant-shell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import merchantRequest from "@/api/merchant";
import MerchantShell from "./components/shell.vue";

const loading = ref(false);
const data = ref<any[]>([]);
const filters = reactive<{ status?: number; orderId: string }>({ status: undefined, orderId: "" });
const pagination = reactive({ pageSize: 10, total: 0, current: 1 });

const columns = [
  { title: "平台订单号", dataIndex: "trade_id", width: 220, ellipsis: true },
  { title: "商户订单号", dataIndex: "order_id", width: 180, ellipsis: true },
  { title: "金额 (USDT)", dataIndex: "amount", width: 130 },
  { title: "法币金额", dataIndex: "money", width: 110 },
  { title: "汇率", dataIndex: "rate", width: 100 },
  { title: "状态", slotName: "status", width: 110 },
  { title: "创建时间", dataIndex: "created_at", width: 180 }
];

const statusText = (s: number) =>
  ({ 1: "等待支付", 2: "交易成功", 3: "订单过期", 4: "已取消", 5: "确认中", 6: "确认失败" } as any)[s] || "未知";

const statusColor = (s: number) =>
  ({ 1: "orange", 2: "green", 3: "gray", 4: "red", 5: "blue", 6: "red" } as any)[s] || "gray";

const fetchData = async () => {
  loading.value = true;
  try {
    const params = new URLSearchParams({
      page: String(pagination.current),
      page_size: String(pagination.pageSize)
    });
    if (filters.status) params.set("status", String(filters.status));
    if (filters.orderId.trim()) params.set("order_id", filters.orderId.trim());

    const { data: res } = await merchantRequest.get(`/api/merchant/order/list?${params.toString()}`);
    data.value = res?.data?.list || [];
    pagination.total = res?.data?.total || 0;
  } catch (e) {
    // 拦截器已提示
  } finally {
    loading.value = false;
  }
};

const reload = () => {
  pagination.current = 1;
  fetchData();
};

const onPageChange = (page: number) => {
  pagination.current = page;
  fetchData();
};

onMounted(fetchData);
</script>

<style scoped>
.panel {
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(23, 43, 99, 0.05);
}

.filters {
  display: flex;
  gap: 10px;
  margin-bottom: 16px;
}

.empty {
  padding: 24px 0;
  color: #a5adba;
}
</style>
