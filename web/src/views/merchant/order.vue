<!--
  商户订单列表页面：分页展示当前登录商户的收款订单及其状态流转。
  版权归属：heimaopay
-->
<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-table
        row-key="id"
        :size="'medium'"
        :bordered="{ cell: true }"
        :loading="loading"
        :columns="columns"
        :data="data"
        :pagination="pagination"
        @page-change="onPageChange"
      >
        <template #status="{ record }">
          <a-tag v-if="record.status === 1" color="orange">等待支付</a-tag>
          <a-tag v-else-if="record.status === 2" color="green">交易成功</a-tag>
          <a-tag v-else-if="record.status === 3" color="gray">订单过期</a-tag>
          <a-tag v-else-if="record.status === 4" color="red">已取消</a-tag>
          <a-tag v-else-if="record.status === 5" color="blue">确认中</a-tag>
          <a-tag v-else-if="record.status === 6" color="red">确认失败</a-tag>
          <a-tag v-else color="gray">未知</a-tag>
        </template>
      </a-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { Message } from "@arco-design/web-vue";
import axios from "axios";

const loading = ref(false);
const data = ref<any[]>([]);
const pagination = reactive({ pageSize: 10, total: 0, current: 1 });

const columns = [
  { title: "订单号", dataIndex: "trade_id", width: 200 },
  { title: "商户订单号", dataIndex: "order_id", width: 150 },
  { title: "金额", dataIndex: "amount", width: 100 },
  { title: "法币金额", dataIndex: "money", width: 100 },
  { title: "状态", slotName: "status", width: 100 },
  { title: "创建时间", dataIndex: "created_at", width: 180 }
];

// 分页拉取当前登录商户的订单列表
const fetchData = async () => {
  loading.value = true;
  try {
    const res = await axios.get(`/api/merchant/order/list?page=${pagination.current}&page_size=${pagination.pageSize}`);
    if (res.data.code === 200) {
      data.value = res.data.data.list || [];
      pagination.total = res.data.data.total || 0;
    }
  } catch (e) {
    Message.error("获取订单列表失败");
  } finally {
    loading.value = false;
  }
};

// 页码变更后重新拉取订单列表
const onPageChange = (page: number) => {
  pagination.current = page;
  fetchData();
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.snow-page { padding: 20px; }
</style>
