<!--
  商户管理页面（超管端）：商户的增删改查、登录账号分配、随机密钥生成与一键复制对接信息。
  版权归属：heimaopay
-->
<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-row style="margin-bottom: 16px">
        <a-button type="primary" @click="handleAdd">
          <template #icon><icon-plus /></template>
          新增商户
        </a-button>
      </a-row>

      <a-table
        row-key="id"
        :size="'medium'"
        :bordered="{ cell: true }"
        :scroll="{ x: 1000 }"
        :loading="loading"
        :columns="columns"
        :data="data"
        :pagination="pagination"
      >
        <template #optional="{ record }">
          <a-space>
            <a-button size="mini" type="primary" status="success" @click="handleCopyInfo(record)">复制对接</a-button>
            <a-button size="mini" @click="handleEdit(record)">编辑</a-button>
            <a-button size="mini" type="primary" @click="handleAssignAccount(record)">分配账号</a-button>
            <a-popconfirm content="确定要删除该商户吗？" @ok="handleDelete(record)">
              <a-button size="mini" status="danger">删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
    </div>
  </div>

  <!-- 新增/编辑 模态框 -->
  <a-modal v-model:visible="modalVisible" :title="form.id ? '修改商户' : '新增商户'" @ok="handleSubmit" :ok-loading="submitLoading">
    <a-form :model="form" layout="vertical">
      <a-form-item label="商户号 (mchNo)" required>
        <a-input v-model="form.mch_no" placeholder="下游商户唯一编号" :disabled="!!form.id" />
      </a-form-item>
      <a-form-item label="商户名称">
        <a-input v-model="form.name" placeholder="请输入商户名称" />
      </a-form-item>
      <a-form-item label="商户密钥 (key)" required>
        <a-space style="width: 100%; display: flex;">
          <a-input v-model="form.api_key" placeholder="点击随机生成" readonly />
          <a-button type="primary" status="success" @click="generateRandomKey">随机生成</a-button>
        </a-space>
      </a-form-item>
      <a-form-item label="钱包地址">
        <a-input v-model="form.wallet_address" placeholder="USDT-TRC20 收款地址" />
      </a-form-item>
      <a-form-item label="产品ID">
        <a-input v-model="form.product_id" placeholder="纯U模式留空" />
      </a-form-item>
      <a-form-item label="异步回调地址">
        <a-input v-model="form.notify_url" placeholder="https://..." />
      </a-form-item>
      <a-form-item label="商户状态">
        <a-radio-group v-model="form.status">
          <a-radio :value="1">启用</a-radio>
          <a-radio :value="0">禁用</a-radio>
        </a-radio-group>
      </a-form-item>
    </a-form>
  </a-modal>

  <!-- 分配登录账号 模态框 -->
  <a-modal v-model:visible="accountModalVisible" title="分配登录账号" @ok="handleAssignAccountSubmit" :ok-loading="accountSubmitLoading">
    <a-form :model="accountForm" layout="vertical">
      <a-form-item label="商户ID (merchant_id)" required>
        <a-input v-model="accountForm.merchant_id" disabled />
      </a-form-item>
      <a-form-item label="登录账号 (username)" required>
        <a-input v-model="accountForm.username" placeholder="请输入登录账号" />
      </a-form-item>
      <a-form-item label="密码 (password)" required>
        <a-input-password v-model="accountForm.password" placeholder="不少于8位且需同时包含字母和数字" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { Message } from "@arco-design/web-vue";
import { IconPlus } from "@arco-design/web-vue/es/icon";
import request from "@/api";

const loading = ref(false);
const submitLoading = ref(false);
const modalVisible = ref(false);
const data = ref<any[]>([]);
const pagination = reactive({ pageSize: 10, total: 0, current: 1 });

// 定义 form 类型，防止 TS 报错
const form = reactive<any>({
  id: 0, mch_no: "", name: "", api_key: "", wallet_address: "", product_id: "", notify_url: "", return_url: "", status: 1, remark: ""
});

// 分配登录账号
const accountModalVisible = ref(false);
const accountSubmitLoading = ref(false);
const accountForm = reactive<any>({ merchant_id: 0, username: "", password: "" });

const columns = [
  { title: "商户号", dataIndex: "mch_no", width: 100 },
  { title: "商户名称", dataIndex: "name", width: 150 },
  { title: "钱包地址", dataIndex: "wallet_address", ellipsis: true },
  { title: "状态", dataIndex: "status", width: 80 },
  { title: "备注", dataIndex: "remark", ellipsis: true },
  { title: "操作", slotName: "optional", fixed: "right", width: 320 }
];

// 拉取商户列表（分页）
const fetchData = async () => {
  loading.value = true;
  try {
    const res = await request.post("/api/merchant/list", { page: pagination.current, size: pagination.pageSize });
    if ((res as any).code === 200) {
      data.value = (res as any).data.list || (res as any).data;
    }
  } catch (e) {
    Message.error("获取商户列表失败");
  } finally {
    loading.value = false;
  }
};

// 打开「新增商户」弹窗并重置表单为初始值
const handleAdd = () => {
  Object.assign(form, { id: 0, mch_no: "", name: "", api_key: "", wallet_address: "", product_id: "", notify_url: "", status: 1, remark: "" });
  modalVisible.value = true;
};

// 打开「编辑商户」弹窗并回填当前记录
const handleEdit = (record: any) => {
  Object.assign(form, record);
  modalVisible.value = true;
};

// 提交新增/修改商户表单（根据 form.id 判断走 add 或 mod 接口）
const handleSubmit = async () => {
  if (!form.mch_no || !form.api_key) return Message.warning("商户号和密钥不能为空");
  submitLoading.value = true;
  try {
    const url = form.id ? "/api/merchant/mod" : "/api/merchant/add";
    const res = await request.post(url, form);
    if ((res as any).code === 200) {
      Message.success("保存成功");
      modalVisible.value = false;
      fetchData();
    } else {
      Message.error((res as any).msg);
    }
  } catch (e) {
    Message.error("请求失败");
  } finally {
    submitLoading.value = false;
  }
};

// 删除指定商户
const handleDelete = async (record: any) => {
  try {
    const res = await request.post("/api/merchant/del", { id: record.id });
    if ((res as any).code === 200) {
      Message.success("删除成功");
      fetchData();
    } else {
      Message.error((res as any).msg);
    }
  } catch (e) {}
};

// 【修复：分配登录账号的请求地址】
// 打开「分配登录账号」弹窗，并预填当前商户的 merchant_id
const handleAssignAccount = (record: any) => {
  Object.assign(accountForm, { merchant_id: record.id, username: "", password: "" });
  accountModalVisible.value = true;
};

// 提交分配登录账号（调用 /api/merchant/user/add）
const handleAssignAccountSubmit = async () => {
  if (!accountForm.username || !accountForm.password) return Message.warning("登录账号和密码不能为空");
  if (accountForm.password.length < 8 || !/[a-zA-Z]/.test(accountForm.password) || !/\d/.test(accountForm.password)) {
    return Message.warning("密码不少于8位且需同时包含字母和数字");
  }
  accountSubmitLoading.value = true;
  try {
    // 这里改成了正确的后端路由 /api/merchant/user/add
    const res = await request.post("/api/merchant/user/add", accountForm);
    if ((res as any).code === 200) {
      Message.success("账号分配成功");
      accountModalVisible.value = false;
    } else {
      Message.error((res as any).msg);
    }
  } catch (e) {
    Message.error("请求失败");
  } finally {
    accountSubmitLoading.value = false;
  }
};

// 【修复：一键复制对接信息（修复审计报告的 C-M12 漏洞，地址改为正确的 unifiedOrder）】
// 一键复制商户对接信息（统一支付网关 / 订单查询网关 / 支付类型）
const handleCopyInfo = (record: any) => {
  const host = window.location.origin;
  const info = `【heimaopay 支付网关对接信息】
商户号 (PID)：${record.mch_no}
商户密钥 (Secret)：${record.api_key || '请点击编辑查看完整密钥'}
统一支付网关：${host}/api/pay/unifiedOrder
订单查询网关：${host}/api/pay/orderQuery
支付类型：USDT-TRC20`;

  navigator.clipboard.writeText(info).then(() => {
    Message.success("对接信息已复制，可直接发给商户！");
  }).catch(() => {
    Message.error("复制失败，请手动选取复制");
  });
};

// 【新增：生成随机密钥】
// 生成 64 位随机商户密钥（crypto.getRandomValues，非 Math.random，保证密钥强度）
const generateRandomKey = () => {
  const bytes = new Uint8Array(32);
  crypto.getRandomValues(bytes);
  form.api_key = Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
  Message.success("已生成新的 64 位随机密钥");
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.snow-page { padding: 20px; }
</style>