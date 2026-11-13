<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-form auto-label-width :model="search">
        <a-row :gutter="16">
          <a-col :xs="24" :sm="24" :md="12" :lg="8">
            <a-form-item label="关键词">
              <a-input v-model="search.keyword" placeholder="通道编码 / 名称 / 上游标识" allow-clear @press-enter="loadList" />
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
                新增通道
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
            <a-popconfirm content="确定删除该通道吗？已绑定商户的通道不可删除" type="warning" @ok="onDelete(record)">
              <a-button size="mini" type="primary" status="danger">删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
    </div>
  </div>

  <a-modal
    v-model:visible="visible"
    :title="editing ? '修改上游通道' : '新增上游通道'"
    :width="dialogWidth('640px')"
    :on-before-ok="submit"
    :ok-loading="submitting"
    unmount-on-close
    @close="resetForm"
    @cancel="resetForm"
  >
    <a-form ref="formRef" auto-label-width :model="form" :rules="rules">
      <a-form-item field="code" label="通道编码">
        <a-input v-model="form.code" placeholder="例如：asiapay_main" allow-clear />
      </a-form-item>
      <a-form-item field="name" label="通道名称">
        <a-input v-model="form.name" placeholder="请输入通道名称" allow-clear />
      </a-form-item>
      <a-form-item field="provider" label="上游标识">
        <a-input v-model="form.provider" placeholder="asiapay" allow-clear />
      </a-form-item>
      <a-form-item field="api_url" label="统一下单接口地址">
        <a-input v-model="form.api_url" placeholder="https://.../api/pay/unifiedOrder" allow-clear />
      </a-form-item>
      <a-form-item field="query_url" label="订单查询接口地址">
        <a-input v-model="form.query_url" placeholder="https://.../api/pay/orderQuery" allow-clear />
      </a-form-item>
      <a-form-item field="mch_no" label="上游商户号 (mchNo)">
        <a-input v-model="form.mch_no" placeholder="上游平台分配的商户号" allow-clear />
      </a-form-item>
      <a-form-item field="api_key" label="上游密钥 (key)">
        <a-input-password v-model="form.api_key" :placeholder="editing ? '留空表示不修改原密钥' : '上游签名密钥，请勿泄露'" allow-clear />
        <template #help>
          <span>密钥仅写入服务端数据库，列表接口只返回是否已配置；下单时由服务端读取并签名。</span>
        </template>
      </a-form-item>
      <a-form-item field="status" label="通道状态">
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
import { computed, onMounted, reactive, ref } from "vue";
import { Message } from "@arco-design/web-vue";
import { useLayoutModel } from "@/hooks/useLayoutModel";
import { getUpstreamListAPI, addUpstreamAPI, modUpstreamAPI, delUpstreamAPI } from "@/api/modules/upstream";

const { dialogWidth } = useLayoutModel();

interface UpstreamRow {
  id: number;
  code: string;
  name: string;
  provider: string;
  api_url: string;
  query_url: string;
  mch_no: string;
  has_key: boolean;
  status: number;
  remark: string;
}

interface UpstreamForm {
  id: number;
  code: string;
  name: string;
  provider: string;
  api_url: string;
  query_url: string;
  mch_no: string;
  api_key: string;
  status: number;
  remark: string;
}

const emptyForm = (): UpstreamForm => ({
  id: 0,
  code: "",
  name: "",
  provider: "asiapay",
  api_url: "",
  query_url: "",
  mch_no: "",
  api_key: "",
  status: 1,
  remark: ""
});

const columns = [
  { title: "ID", dataIndex: "id", align: "center", width: 80 },
  { title: "通道编码", dataIndex: "code", align: "center", width: 150 },
  { title: "名称", dataIndex: "name", align: "center", width: 140 },
  { title: "上游标识", dataIndex: "provider", align: "center", width: 120 },
  { title: "上游商户号", dataIndex: "mch_no", align: "center", width: 150, ellipsis: true },
  { title: "密钥", dataIndex: "has_key", slotName: "has_key", align: "center", width: 100 },
  { title: "下单地址", dataIndex: "api_url", align: "center", width: 260, ellipsis: true },
  { title: "状态", dataIndex: "status", slotName: "status", align: "center", width: 90 },
  { title: "操作", slotName: "optional", align: "center", fixed: "right", width: 150 }
];

const rows = ref<UpstreamRow[]>([]);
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
const form = ref<UpstreamForm>(emptyForm());

const rules = computed(() => ({
  code: [{ required: true, message: "请输入通道编码" }],
  api_url: [{ required: true, message: "请输入统一下单接口地址" }],
  mch_no: [{ required: true, message: "请输入上游商户号" }],
  api_key: editing.value ? [] : [{ required: true, message: "请输入上游密钥" }]
}));

const loadList = async () => {
  loading.value = true;
  try {
    const res = await getUpstreamListAPI({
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

const openMod = (record: UpstreamRow) => {
  form.value = {
    id: record.id,
    code: record.code,
    name: record.name,
    provider: record.provider,
    api_url: record.api_url,
    query_url: record.query_url,
    mch_no: record.mch_no,
    api_key: "",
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
    if (editing.value) await modUpstreamAPI(payload);
    else await addUpstreamAPI(payload);
    Message.success(editing.value ? "修改成功" : "新增成功");
    resetForm();
    await loadList();
    return true;
  } catch (error: any) {
    console.error("保存上游通道失败:", error);
    if (!error?.code) Message.error("保存失败，请稍后重试");
    return false;
  } finally {
    submitting.value = false;
  }
};

const onDelete = async (record: UpstreamRow) => {
  try {
    await delUpstreamAPI({ id: record.id });
    Message.success("删除成功");
    await loadList();
  } catch (error: any) {
    console.error("删除上游通道失败:", error);
    if (!error?.code) Message.error("删除失败，请稍后重试");
  }
};

onMounted(loadList);
</script>

<style lang="scss" scoped>
.search-btn {
  margin-bottom: 20px;
}
</style>
