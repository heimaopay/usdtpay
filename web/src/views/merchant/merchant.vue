<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-form auto-label-width :model="search">
        <a-row :gutter="16">
          <a-col :xs="24" :sm="24" :md="12" :lg="8">
            <a-form-item label="关键词">
              <a-input v-model="search.keyword" placeholder="商户号 / 名称 / 钱包地址" allow-clear @press-enter="loadList" />
            </a-form-item>
          </a-col>
          <a-col :xs="24" :sm="24" :md="12" :lg="16">
            <a-space class="search-btn" wrap>
              <a-button type="primary" @click="handleSearch">
                <template #icon><icon-search /></template>
                查询
              </a-button>
              <a-button @click="handleReset">
                <template #icon><icon-refresh /></template>
                重置
              </a-button>
              <a-button type="primary" status="success" @click="openAdd">
                <template #icon><icon-plus /></template>
                新增商户
              </a-button>
            </a-space>
          </a-col>
        </a-row>
      </a-form>

      <a-table
        row-key="id"
        size="small"
        :bordered="{ cell: true }"
        :scroll="{ x: '100%', y: '100%', minWidth: 1100 }"
        :loading="loading"
        :columns="columns"
        :data="rows"
        :pagination="pagination"
        @page-change="onPageChange"
        @page-size-change="onPageSizeChange"
      >
        <template #has_key="{ record }">
          <a-tag size="small" :color="record.has_key ? 'green' : 'red'">
            {{ record.has_key ? "已配置" : "未配置" }}
          </a-tag>
        </template>
        <template #status="{ record }">
          <a-tag size="small" :color="record.status === 1 ? 'green' : 'red'">
            {{ record.status === 1 ? "启用" : "停用" }}
          </a-tag>
        </template>
        <template #optional="{ record }">
          <a-space wrap>
            <a-button size="mini" @click="openMod(record)">修改</a-button>
            <a-popconfirm content="确定删除该商户吗？" type="warning" @ok="onDelete(record)">
              <a-button size="mini" type="primary" status="danger">删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
    </div>
  </div>

  <a-modal
    v-model:visible="visible"
    :title="editing ? '修改商户' : '新增商户'"
    :width="dialogWidth('640px')"
    :on-before-ok="submit"
    :ok-loading="submitting"
    unmount-on-close
    @close="resetForm"
    @cancel="resetForm"
  >
    <a-form ref="formRef" auto-label-width :model="form" :rules="rules">
      <a-form-item field="mch_no" label="商户号 (mchNo)">
        <a-input v-model="form.mch_no" placeholder="下游商户唯一编号" allow-clear />
      </a-form-item>
      <a-form-item field="name" label="商户名称">
        <a-input v-model="form.name" placeholder="请输入商户名称" allow-clear />
      </a-form-item>
      <a-form-item field="api_key" label="商户密钥 (key)">
        <a-input-password v-model="form.api_key" :placeholder="editing ? '留空表示不修改原密钥' : '用于签名，请勿泄露'" allow-clear />
        <template #help>
          <span v-if="editing">密钥不会回显；留空保持原值。服务端永不向浏览器下发密钥明文。</span>
          <span v-else>密钥仅写入服务端数据库，列表接口只返回是否已配置。</span>
        </template>
      </a-form-item>
      <a-form-item field="wallet_address" label="钱包地址">
        <a-input v-model="form.wallet_address" placeholder="USDT-TRC20 收款地址" allow-clear />
      </a-form-item>
      <a-form-item field="product_id" label="产品ID (productId)">
        <a-input v-model="form.product_id" placeholder="上游产品ID，留空则使用商户默认值" allow-clear />
      </a-form-item>
      <a-form-item field="upstream_id" label="绑定上游通道">
        <a-select v-model="form.upstream_id" placeholder="请选择上游通道" allow-clear>
          <a-option :value="0">未绑定</a-option>
          <a-option v-for="item in upstreamOptions" :key="item.id" :value="item.id">
            {{ item.code }} {{ item.name ? "· " + item.name : "" }}
          </a-option>
        </a-select>
      </a-form-item>
      <a-form-item field="notify_url" label="异步回调地址">
        <a-input v-model="form.notify_url" placeholder="https://..." allow-clear />
      </a-form-item>
      <a-form-item field="return_url" label="支付跳转地址">
        <a-input v-model="form.return_url" placeholder="https://..." allow-clear />
      </a-form-item>
      <a-form-item field="status" label="商户状态">
        <a-select v-model="form.status">
          <a-option :value="1">启用</a-option>
          <a-option :value="0">停用</a-option>
        </a-select>
      </a-form-item>
      <a-form-item field="remark" label="备注">
        <a-textarea v-model="form.remark" placeholder="选填" allow-clear />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup lang="ts">

import { Message } from "@arco-design/web-vue";

const handleCopyInfo = (record: any) => {
  const host = window.location.origin;
  const info = `【heimaopay 支付网关对接信息】
商户号 (PID)：${record.mch_no}
商户密钥 (Secret)：${record.api_key || '请点击编辑查看完整密钥'}
支付网关：${host}/payments/epay/v1/order/create-transaction
查单网关：${host}/payments/epay/v1/order/query
支付类型：USDT-TRC20`;

  navigator.clipboard.writeText(info).then(() => {
    Message.success("对接信息已复制，可直接发给商户！");
  }).catch(() => {
    Message.error("复制失败，请手动选取复制");
  });
};

const generateRandomKey = () => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
  let result = '';
  for (let i = 0; i < 32; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  form.api_key = result;
  Message.success("已生成新的 32 位随机密钥，请记得保存");
};

import { computed, onMounted, reactive, ref } from "vue";
import { Message } from "@arco-design/web-vue";
import { useLayoutModel } from "@/hooks/useLayoutModel";
import {
  getMerchantListAPI,
  addMerchantAPI,
  modMerchantAPI,
  delMerchantAPI,
  getMerchantOptionsAPI
} from "@/api/modules/merchant";

const { dialogWidth } = useLayoutModel();

interface MerchantRow {
  id: number;
  mch_no: string;
  name: string;
  has_key: boolean;
  wallet_address: string;
  product_id: string;
  notify_url: string;
  return_url: string;
  upstream_id: number;
  status: number;
  remark: string;
}

interface MerchantForm {
  id: number;
  mch_no: string;
  name: string;
  api_key: string;
  wallet_address: string;
  product_id: string;
  notify_url: string;
  return_url: string;
  upstream_id: number;
  status: number;
  remark: string;
}

const emptyForm = (): MerchantForm => ({
  id: 0,
  mch_no: "",
  name: "",
  api_key: "",
  wallet_address: "",
  product_id: "",
  notify_url: "",
  return_url: "",
  upstream_id: 0,
  status: 1,
  remark: ""
});

const columns = [
  { title: "ID", dataIndex: "id", align: "center", width: 80 },
  { title: "商户号", dataIndex: "mch_no", align: "center", width: 160 },
  { title: "名称", dataIndex: "name", align: "center", width: 140 },
  { title: "密钥", dataIndex: "has_key", slotName: "has_key", align: "center", width: 100 },
  { title: "钱包地址", dataIndex: "wallet_address", align: "center", width: 240, ellipsis: true },
  { title: "产品ID", dataIndex: "product_id", align: "center", width: 140, ellipsis: true },
  { title: "上游通道", dataIndex: "upstream_id", align: "center", width: 100 },
  { title: "状态", dataIndex: "status", slotName: "status", align: "center", width: 90 },
  { title: "操作", slotName: "optional", align: "center", fixed: "right", width: 150 }
];

const rows = ref<MerchantRow[]>([]);
const loading = ref(false);
const search = reactive({ keyword: "" });
const pagination = ref({
  showPageSize: true,
  showTotal: true,
  current: 1,
  pageSize: 10,
  total: 0
});

const visible = ref(false);
const editing = computed(() => form.value.id > 0);
const submitting = ref(false);
const formRef = ref();
const form = ref<MerchantForm>(emptyForm());
const upstreamOptions = ref<Array<{ id: number; code: string; name: string }>>([]);

const rules = computed(() => ({
  mch_no: [{ required: true, message: "请输入商户号" }],
  api_key: editing.value ? [] : [{ required: true, message: "请输入商户密钥" }]
}));

const loadList = async () => {
  loading.value = true;
  try {
    const res = await getMerchantListAPI({
      page: pagination.value.current,
      size: pagination.value.pageSize,
      sort: "desc",
      keyword: search.keyword
    });
    rows.value = res?.data || [];
    pagination.value.total = res?.total || 0;
  } finally {
    loading.value = false;
  }
};

const loadOptions = async () => {
  try {
    const res = await getMerchantOptionsAPI();
    upstreamOptions.value = res?.data || [];
  } catch (error) {
    console.error("读取上游通道选项失败:", error);
  }
};

const handleSearch = () => {
  pagination.value.current = 1;
  loadList();
};

const handleReset = () => {
  search.keyword = "";
  handleSearch();
};

const onPageChange = (page: number) => {
  pagination.value.current = page;
  loadList();
};

const onPageSizeChange = (size: number) => {
  pagination.value.pageSize = size;
  pagination.value.current = 1;
  loadList();
};

const openAdd = () => {
  form.value = emptyForm();
  visible.value = true;
};

const openMod = (record: MerchantRow) => {
  form.value = {
    id: record.id,
    mch_no: record.mch_no,
    name: record.name,
    api_key: "",
    wallet_address: record.wallet_address,
    product_id: record.product_id,
    notify_url: record.notify_url,
    return_url: record.return_url,
    upstream_id: record.upstream_id,
    status: record.status,
    remark: record.remark
  };
  visible.value = true;
};

const resetForm = () => {
  formRef.value?.resetFields();
  form.value = emptyForm();
};

const submit = async (): Promise<boolean> => {
  const errors = await formRef.value?.validate();
  if (errors) return false;

  submitting.value = true;
  try {
    const payload: any = { ...form.value };
    if (editing.value && !payload.api_key) delete payload.api_key;
    if (editing.value) await modMerchantAPI(payload);
    else await addMerchantAPI(payload);
    Message.success(editing.value ? "修改成功" : "新增成功");
    resetForm();
    await loadList();
    return true;
  } catch (error: any) {
    console.error("保存商户失败:", error);
    if (!error?.code) Message.error("保存失败，请稍后重试");
    return false;
  } finally {
    submitting.value = false;
  }
};

const onDelete = async (record: MerchantRow) => {
  try {
    await delMerchantAPI({ id: record.id });
    Message.success("删除成功");
    await loadList();
  } catch (error: any) {
    console.error("删除商户失败:", error);
    if (!error?.code) Message.error("删除失败，请稍后重试");
  }
};

onMounted(() => {
  loadList();
  loadOptions();
});
</script>

<style lang="scss" scoped>
.search-btn {
  margin-bottom: 20px;
}
</style>
