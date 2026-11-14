<template>
  <div class="snow-page">
    <div class="snow-inner">
      <a-row :gutter="16" style="margin: 16px 0">
        <a-col :xs="24" :sm="24" :md="12">
          <a-space size="medium" wrap>
            <a-button type="primary" @click="showSyncModal">
              <template #icon>
                <icon-settings />
              </template>
              同步配置
            </a-button>
            <a-button type="primary" @click="showAtomModal" :status="'danger'">
              <template #icon>
                <icon-robot-add />
              </template>
              支付颗粒度
            </a-button>
            <!-- 【新增的 C2C 按钮：直接弹窗，不跳路由】 -->
            <a-button type="primary" status="success" @click="c2cModalVisible = true">
              <template #icon>
                <icon-swap />
              </template>
              C2C 汇率配置
            </a-button>
          </a-space>
        </a-col>
      </a-row>
      <a-table
        row-key="key"
        :size="'medium'"
        :bordered="{ cell: true }"
        :scroll="{ x: 590, y: 600 }"
        :loading="loading"
        :columns="columns"
        :data="data"
        v-model:selectedKeys="selectedKeys"
        :pagination="false"
      >
        <template #fiat="{ record }">
          <span class="fiat-display">
            {{ getFiatFlag(record.fiat) }} <strong>{{ record.fiat }}</strong>
          </span>
        </template>
        <template #crypto="{ record }">
          <a-tag :color="getCryptoColor(record.crypto)" :bordered="true">
            {{ record.crypto }}
          </a-tag>
        </template>
        <template #syntax="{ record }">
          <div class="syntax-display">
            <span class="syntax-value">{{ record.syntax || "无" }}</span>
            <span class="syntax-description">{{ getTableSyntaxDescription(record.syntax) }}</span>
          </div>
        </template>
        <template #optional="{ record }">
          <a-space wrap>
            <a-button size="mini" type="primary" @click="onEdit(record)">编辑</a-button>
          </a-space>
        </template>
      </a-table>
    </div>
  </div>

  <!-- 【新增的 C2C 弹窗】 -->
  <a-modal v-model:visible="c2cModalVisible" title="C2C 汇率源配置" :width="800" :footer="null">
    <C2CConfig @save-success="getCommonTableList" />
  </a-modal>

  <!-- 编辑汇率语法模态框 -->
  <a-modal
    v-model:visible="editModalVisible"
    title="编辑汇率语法"
    @ok="handleEditSubmit"
    @cancel="handleEditCancel"
    :ok-loading="editLoading"
    :width="editDialogWidth"
    class="edit-modal"
  >
    <a-form ref="editFormRef" :model="editForm" layout="vertical">
      <a-row :gutter="12">
        <a-col :xs="24" :sm="24" :md="12">
          <a-form-item label="交易法币">
            <a-input v-model="editForm.fiat" readonly size="small">
              <template #prefix>{{ getFiatFlag(editForm.fiat) }}</template>
            </a-input>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="24" :md="12">
          <a-form-item label="加密货币">
            <a-tag :color="getCryptoColor(editForm.crypto)" :bordered="true">
              {{ editForm.crypto }}
            </a-tag>
          </a-form-item>
        </a-col>
      </a-row>

      <a-form-item label="汇率规则">
        <a-radio-group v-model="syntaxType" @change="handleSyntaxTypeChange">
          <a-radio value="market">市场汇率</a-radio>
          <a-radio value="">固定汇率</a-radio>
          <a-radio value="fixed">固定浮动</a-radio>
          <a-radio value="~">比例浮动</a-radio>
        </a-radio-group>
      </a-form-item>

      <a-form-item label="数值" v-if="syntaxType !== 'market'">
        <a-input-number
          v-model="syntaxValue"
          :placeholder="getSyntaxPlaceholder()"
          :min="syntaxType === '~' ? 0.000001 : syntaxType === 'fixed' ? -999999 : 0"
          :max="syntaxType === '~' ? 10 : 999999"
          :step="syntaxType === '~' ? 0.000001 : 0.01"
          style="width: 100%"
        >
          <template #prefix v-if="syntaxType && syntaxType !== 'fixed'">
            <span class="syntax-prefix">{{ syntaxType }}</span>
          </template>
        </a-input-number>
      </a-form-item>

      <div v-if="formSyntaxDescription" class="syntax-tip">
        <a-typography-text type="secondary">
          <icon-info-circle style="margin-right: 4px" />
          {{ formSyntaxDescription }}
        </a-typography-text>
      </div>
    </a-form>
  </a-modal>

  <!-- 同步频率设置模态框 -->
  <a-modal
    v-model:visible="syncModalVisible"
    title="汇率同步配置"
    :on-before-ok="handleSyncSubmit"
    @cancel="handleSyncCancel"
    :ok-loading="syncLoading"
    :width="syncDialogWidth"
    class="sync-modal"
  >
    <a-form ref="syncFormRef" :model="syncForm" layout="vertical">
      <a-form-item label="同步频率（分钟）">
        <a-input-number
          v-model="syncForm.minutes"
          :min="10"
          :max="1440"
          :precision="0"
          placeholder="请输入同步频率"
          style="width: 100%"
        />
      </a-form-item>

      <a-form-item label="API 接口">
        <a-select v-model="syncForm.apiUrlPreset" placeholder="请选择 API 接口" style="width: 100%">
          <a-option v-for="option in apiUrlOptions" :key="option.value" :value="option.value" :label="option.label">
            {{ option.label }}
          </a-option>
        </a-select>
      </a-form-item>

      <a-form-item v-if="syncForm.apiUrlPreset === customApiUrlPreset" label="自建接口">
        <a-input v-model="syncForm.customApiUrl" placeholder="请输入自建 Coingecko API 接口地址" allow-clear style="width: 100%" />
      </a-form-item>

      <a-form-item label="API Key">
        <a-input v-model="syncForm.apiKey" placeholder="请输入 API Key（可选）" allow-clear style="width: 100%" />
      </a-form-item>

      <a-form-item label="汇率保留天数">
        <a-input-number
          v-model="syncForm.historyDays"
          :min="1"
          :max="365"
          :precision="0"
          placeholder="请输入汇率保留天数"
          style="width: 100%"
        />
      </a-form-item>

      <div class="sync-tip">
        <a-typography-text type="secondary">
          <icon-info-circle style="margin-right: 4px" />
          同步频率：10-1440分钟，推荐60分钟<br />
          官方接口：免费但有速率限制，配置
          <a-link href="https://www.coingecko.com/" target="_blank" :hoverable="false">API Key</a-link>
          可解除限制<br />
          开源接口：作者提供的免费缓存接口（落后官方接口3分钟），无速率限制<br />
          自建接口：可填写兼容 Coingecko /api/v3/simple/price 的接口根地址<br />
          <hr />
          <b class="sync-warning">官方接口特指 CoinGecko，是全球最大的独立加密货币数据聚合平台之一</b>
        </a-typography-text>
      </div>
    </a-form>
  </a-modal>

  <!-- 支付颗粒度设置模态框 -->
  <a-modal
    v-model:visible="atomModalVisible"
    title="设置支付颗粒度"
    @ok="handleAtomSubmit"
    @cancel="handleAtomCancel"
    :ok-loading="atomLoading"
    :width="atomDialogWidth"
    class="atom-modal"
  >
    <a-form ref="atomFormRef" :model="atomForm" layout="vertical">
      <!-- 取值范围 / 精度 / 步进统一由 atomInputProps 提供，避免逐行复制出现约束不一致 -->
      <a-form-item label="USDT 颗粒度">
        <a-input-number v-model="atomForm.usdt" v-bind="atomInputProps('usdt')" style="width: 100%" />
      </a-form-item>
      <a-form-item label="USDC 颗粒度">
        <a-input-number v-model="atomForm.usdc" v-bind="atomInputProps('usdc')" style="width: 100%" />
      </a-form-item>
      <a-form-item label="TRX 颗粒度">
        <a-input-number v-model="atomForm.trx" v-bind="atomInputProps('trx')" style="width: 100%" />
      </a-form-item>
      <a-form-item label="BNB 颗粒度">
        <a-input-number v-model="atomForm.bnb" v-bind="atomInputProps('bnb')" style="width: 100%" />
      </a-form-item>
      <a-form-item label="ETH 颗粒度">
        <a-input-number v-model="atomForm.eth" v-bind="atomInputProps('eth')" style="width: 100%" />
      </a-form-item>
      <a-form-item label="GRAM 颗粒度">
        <a-input-number v-model="atomForm.gram" v-bind="atomInputProps('gram')" style="width: 100%" />
      </a-form-item>

      <div class="atom-tip">
        <a-typography-text type="secondary">
          <icon-info-circle style="margin-right: 4px" />
          支付数额递增时的最小单位，支付数额的最终保留位数；除非你明确知道其功能含义，一般情况下不推荐修改。
        </a-typography-text>
      </div>
    </a-form>
  </a-modal>
</template>

<script setup lang="ts">
import { computed, ref, reactive } from "vue";
import { Message } from "@arco-design/web-vue";
import { IconInfoCircle } from "@arco-design/web-vue/es/icon";
import { getSyntaxListAPI, setSyntaxAPI } from "@/api/modules/rate/index";
import { getsConfAPI, setsConfAPI } from "@/api/modules/conf/index";
import { List, EditForm } from "./syntax";
import { getFiatFlag, getCryptoColor } from "@/views/rate/common";
import { useLayoutModel } from "@/hooks/useLayoutModel";
// 【新增引入】直接引入你的 C2C 组件
import C2CConfig from "./c2c-config.vue";

const { dialogWidth } = useLayoutModel();
const editDialogWidth = computed(() => dialogWidth("480px"));
const syncDialogWidth = computed(() => dialogWidth("480px"));
const atomDialogWidth = computed(() => dialogWidth("400px"));
const selectedKeys = ref<string[]>([]);
const loading = ref<boolean>(false);
const data = reactive<List[]>([]);
const editModalVisible = ref<boolean>(false);
const editLoading = ref<boolean>(false);
const editFormRef = ref();
const syntaxType = ref<string>("");
const syntaxValue = ref<number | undefined>(undefined);

// 【新增状态控制】
const c2cModalVisible = ref<boolean>(false);

const editForm = reactive<EditForm>({
  fiat: "",
  crypto: "",
  syntax: ""
});

const columns = [
  {
    title: "交易法币",
    dataIndex: "fiat",
    align: "center",
    width: 100,
    slotName: "fiat",
    filterable: {
      filters: [
        { text: "🇨🇳 CNY", value: "CNY" },
        { text: "🇺🇸 USD", value: "USD" },
        { text: "🇯🇵 JPY", value: "JPY" },
        { text: "🇪🇺 EUR", value: "EUR" },
        { text: "🇬🇧 GBP", value: "GBP" }
      ],
      filter: (fiat: any, record: any) => fiat.includes(record.fiat),
      multiple: true
    }
  },
  {
    title: "加密货币",
    dataIndex: "crypto",
    align: "center",
    width: 100,
    slotName: "crypto",
    filterable: {
      filters: [
        { text: "USDT", value: "USDT" },
        { text: "USDC", value: "USDC" },
        { text: "TRX", value: "TRX" },
        { text: "ETH", value: "ETH" },
        { text: "BNB", value: "BNB" },
        { text: "TON", value: "TON" },
        { text: "GRAM", value: "GRAM" }
      ],
      filter: (crypto: any, record: any) => crypto.includes(record.crypto),
      multiple: true
    }
  },
  {
    title: "汇率浮动",
    dataIndex: "syntax",
    slotName: "syntax",
    width: 300
  },
  {
    title: "操作",
    slotName: "optional",
    align: "center",
    fixed: "right",
    width: 90
  }
];

// 统一数值格式化：去掉多余的 0，并拦截 NaN/Infinity 泄漏到接口
const formatSyntaxValue = (val: number) => {
  if (!Number.isFinite(val)) return "";
  return parseFloat(val.toFixed(6)).toString();
};

// 统一数值转换：空串/null/非数字统一返回 undefined，避免 NaN 参与计算与比较
const toFiniteNumber = (value: unknown): number | undefined => {
  if (value === null || value === undefined || value === "") return undefined;
  const num = Number(value);
  return Number.isFinite(num) ? num : undefined;
};

const parseSyntax = (syntax: string | null | undefined) => {
  const raw = typeof syntax === "string" ? syntax.trim() : "";
  if (!raw) return { type: "market", value: undefined };
  if (raw.startsWith("~")) return { type: "~", value: toFiniteNumber(raw.substring(1)) };
  if (raw.startsWith("+")) return { type: "fixed", value: toFiniteNumber(raw.substring(1)) };
  if (raw.startsWith("-")) {
    const value = toFiniteNumber(raw.substring(1));
    return { type: "fixed", value: value === undefined ? undefined : -value };
  }
  return { type: "", value: toFiniteNumber(raw) };
};

const generateSyntax = () => {
  if (syntaxType.value === "market") return "";
  const value = toFiniteNumber(syntaxValue.value);
  if (value === undefined) return "";
  if (syntaxType.value === "fixed") {
    return value >= 0 ? `+${formatSyntaxValue(value)}` : `-${formatSyntaxValue(Math.abs(value))}`;
  }
  return `${syntaxType.value}${formatSyntaxValue(value)}`;
};

const getSyntaxPlaceholder = () => {
  const placeholders: Record<string, string> = {
    fixed: "如：0.3 或 -0.2",
    "~": "如：1.020000 或 0.970000",
    "": "如：7.4",
    market: ""
  };
  return placeholders[syntaxType.value] ?? "";
};

const getTableSyntaxDescription = (syntax: string) => {
  if (syntax === "" || syntax === null || syntax === undefined) return "汇率随市场自由波动";
  const parsed = parseSyntax(syntax);
  const value = parsed.value;
  if (value === undefined) return "汇率规则格式异常，请重新编辑";
  switch (parsed.type) {
    case "fixed":
      if (value > 0) return `订单汇率 = 基准汇率 + ${formatSyntaxValue(value)}`;
      if (value < 0) return `订单汇率 = 基准汇率 - ${formatSyntaxValue(Math.abs(value))}`;
      return `订单汇率 = 基准汇率`;
    case "~":
      return value !== 1 ? `订单汇率 = 基准汇率 * ${formatSyntaxValue(value)}` : `订单汇率 = 基准汇率`;
    default:
      return `订单汇率强制固定 ${formatSyntaxValue(value)}，不随市场变化`;
  }
};

// 使用 computed 缓存，避免模板中重复调用函数带来的重复格式化
const formSyntaxDescription = computed(() => {
  const value = toFiniteNumber(syntaxValue.value);
  switch (syntaxType.value) {
    case "market":
      return "订单汇率 = 基准汇率，实时跟随市场波动";
    case "fixed":
      if (value === undefined) return "订单汇率 = 基准汇率 ± 数值（正数增加，负数减少）";
      if (value > 0) return `订单汇率 = 基准汇率 + ${formatSyntaxValue(value)}`;
      if (value < 0) return `订单汇率 = 基准汇率 - ${formatSyntaxValue(Math.abs(value))}`;
      return "订单汇率 = 基准汇率";
    case "~":
      if (value === undefined) return "订单汇率 = 基准汇率 * 数值";
      return value !== 1 ? `订单汇率 = 基准汇率 * ${formatSyntaxValue(value)}` : "订单汇率 = 基准汇率";
    default:
      return value !== undefined
        ? `订单汇率强制固定 ${formatSyntaxValue(value)}，固定汇率不会变化`
        : "订单汇率强制固定为指定数值，固定汇率不会变化";
  }
});

const handleSyntaxTypeChange = () => {
  if (syntaxType.value === "market") {
    syntaxValue.value = undefined;
    return;
  }
  if (syntaxType.value === "~") {
    // 比例浮动是倍率，缺省 1 表示与基准汇率一致
    if (toFiniteNumber(syntaxValue.value) === undefined || syntaxValue.value === 0) {
      syntaxValue.value = 1.0;
    }
    return;
  }
  if (syntaxType.value === "fixed") {
    // 倍率 1 切换到固定浮动等价于 0 浮动
    if (syntaxValue.value === 1) syntaxValue.value = 0;
    return;
  }
  // 固定汇率必须是正数，清空沿用自其它模式的值，避免误存 0 或倍率
  const current = toFiniteNumber(syntaxValue.value);
  if (current === undefined || current <= 1) {
    syntaxValue.value = undefined;
  }
};

const getCommonTableList = async () => {
  loading.value = true;
  try {
    const res = await getSyntaxListAPI();
    data.splice(0, data.length, ...(res?.data ?? []));
  } catch (error) {
    console.error("获取汇率语法列表失败:", error);
    Message.error("获取汇率语法列表失败");
  } finally {
    loading.value = false;
  }
};

const onEdit = (record: List) => {
  editForm.fiat = record.fiat;
  editForm.crypto = record.crypto;
  editForm.syntax = record.syntax;
  const parsed = parseSyntax(record.syntax);
  syntaxType.value = parsed.type;
  syntaxValue.value = parsed.value;
  editModalVisible.value = true;
};

const handleEditSubmit = async () => {
  try {
    if (!editForm.fiat || !editForm.crypto) {
      Message.error("交易对信息不完整");
      return;
    }
    if (syntaxType.value !== "market") {
      const value = toFiniteNumber(syntaxValue.value);
      if (value === undefined) {
        Message.error("请输入有效的数值");
        return;
      }
      if (syntaxType.value === "~" && value <= 0) {
        Message.error("比例浮动数值必须大于 0");
        return;
      }
      // 固定汇率为 0 会导致订单金额异常，必须为正数
      if (syntaxType.value === "" && value <= 0) {
        Message.error("固定汇率必须大于 0");
        return;
      }
    }
    editLoading.value = true;
    const syntax = generateSyntax();
    await setSyntaxAPI({ fiat: editForm.fiat, crypto: editForm.crypto, syntax: syntax });
    Message.success("编辑成功");
    editModalVisible.value = false;
    await getCommonTableList();
  } catch (error) {
    console.error("编辑失败:", error);
    Message.error("编辑失败");
  } finally {
    editLoading.value = false;
  }
};

const handleEditCancel = () => {
  editModalVisible.value = false;
  editFormRef.value?.resetFields();
  syntaxType.value = "";
  syntaxValue.value = undefined;
};

const syncModalVisible = ref<boolean>(false);
const syncLoading = ref<boolean>(false);
const syncFormRef = ref();

const syncForm = reactive({
  minutes: 60,
  apiUrlPreset: "https://api.coingecko.com",
  customApiUrl: "",
  apiKey: "",
  historyDays: 30
});

const customApiUrlPreset = "custom";

const apiUrlOptions = [
  { label: "官方接口 免费额度存在速率限制", value: "https://api.coingecko.com" },
  { label: "作者自建 开源免费 没有速率限制", value: "https://api.bepusdt.online" },
  { label: "自建接口 自行搭建并输入 URL", value: customApiUrlPreset }
];

const normalizeApiUrl = (value: string) => value.trim().replace(/\/+$/, "");
const builtInApiUrlValues = apiUrlOptions.filter(option => option.value !== customApiUrlPreset).map(option => option.value);

const isValidApiUrl = (value: string) => {
  try {
    const url = new URL(value);
    return url.protocol === "http:" || url.protocol === "https:";
  } catch {
    return false;
  }
};

const syncApiUrlForm = (value?: string) => {
  const apiUrl = normalizeApiUrl(value || "https://api.coingecko.com");
  if (builtInApiUrlValues.includes(apiUrl)) {
    syncForm.apiUrlPreset = apiUrl;
    syncForm.customApiUrl = "";
    return;
  }
  syncForm.apiUrlPreset = customApiUrlPreset;
  syncForm.customApiUrl = apiUrl;
};

const resetSyncForm = () => {
  syncForm.minutes = 60;
  syncApiUrlForm("https://api.coingecko.com");
  syncForm.apiKey = "";
  syncForm.historyDays = 30;
};

const showSyncModal = async () => {
  try {
    const res = await getsConfAPI({
      keys: ["rate_sync_interval", "rate_sync_coingecko_api_url", "rate_sync_coingecko_api_key", "rate_sync_history_days"]
    });
    if (res.data) {
      if (res.data.rate_sync_interval) {
        const seconds = parseInt(res.data.rate_sync_interval);
        const minutes = Math.round(seconds / 60);
        syncForm.minutes = minutes;
      } else {
        syncForm.minutes = 60;
      }
      syncApiUrlForm(res.data.rate_sync_coingecko_api_url);
      syncForm.apiKey = res.data.rate_sync_coingecko_api_key || "";
      syncForm.historyDays = res.data.rate_sync_history_days ? parseInt(res.data.rate_sync_history_days) : 30;
    } else {
      resetSyncForm();
    }
  } catch (error) {
    console.error("获取同步频率配置失败:", error);
    resetSyncForm();
    Message.warning("获取当前配置失败，使用默认值");
  }
  syncModalVisible.value = true;
};

const handleSyncSubmit = async () => {
  try {
    if (!syncForm.minutes || syncForm.minutes < 10 || syncForm.minutes > 1440) {
      Message.error("请输入有效的同步频率（10-1440分钟）");
      return false;
    }
    const apiUrl = syncForm.apiUrlPreset === customApiUrlPreset ? normalizeApiUrl(syncForm.customApiUrl) : syncForm.apiUrlPreset;
    if (!apiUrl) {
      Message.error("请输入自建接口地址");
      return false;
    }
    if (!isValidApiUrl(apiUrl)) {
      Message.error("请输入有效的 API 接口地址");
      return false;
    }
    if (!syncForm.historyDays || syncForm.historyDays < 1 || syncForm.historyDays > 365) {
      Message.error("请输入有效的汇率保留天数（1-365天）");
      return false;
    }
    syncLoading.value = true;
    const seconds = syncForm.minutes * 60;
    if (syncForm.apiUrlPreset === customApiUrlPreset) {
      syncForm.customApiUrl = apiUrl;
    }
    await setsConfAPI([
      { key: "rate_sync_interval", value: seconds.toString() },
      { key: "rate_sync_coingecko_api_url", value: apiUrl },
      { key: "rate_sync_coingecko_api_key", value: syncForm.apiKey },
      { key: "rate_sync_history_days", value: syncForm.historyDays.toString() }
    ]);
    Message.success("汇率同步配置已保存");
    return true;
  } catch (error) {
    console.error("设置同步配置失败:", error);
    Message.error("设置失败");
    return false;
  } finally {
    syncLoading.value = false;
  }
};

const handleSyncCancel = () => {
  syncModalVisible.value = false;
  syncFormRef.value?.resetFields();
  resetSyncForm();
};

type AtomKey = "usdt" | "usdc" | "trx" | "bnb" | "eth" | "gram";

interface AtomFieldConfig {
  key: AtomKey;
  label: string;
  defaultValue: number;
  min: number;
  max: number;
  step: number;
  precision: number;
  placeholder: string;
}

const ATOM_MAX = 100;

// 颗粒度字段配置：precision 与 min 的小数位保持一致，避免出现超出最小单位的精度
const atomFieldConfigs: AtomFieldConfig[] = [
  { key: "usdt", label: "USDT 颗粒度", defaultValue: 0.01, min: 0.000001, max: ATOM_MAX, step: 0.000001, precision: 6, placeholder: "推荐0.01" },
  { key: "usdc", label: "USDC 颗粒度", defaultValue: 0.01, min: 0.000001, max: ATOM_MAX, step: 0.000001, precision: 6, placeholder: "推荐0.01" },
  { key: "trx", label: "TRX 颗粒度", defaultValue: 0.01, min: 0.000001, max: ATOM_MAX, step: 0.000001, precision: 6, placeholder: "推荐0.01" },
  { key: "bnb", label: "BNB 颗粒度", defaultValue: 0.00001, min: 0.00000001, max: ATOM_MAX, step: 0.00001, precision: 8, placeholder: "推荐0.00001" },
  { key: "eth", label: "ETH 颗粒度", defaultValue: 0.000001, min: 0.00000001, max: ATOM_MAX, step: 0.000001, precision: 8, placeholder: "推荐0.000001" },
  { key: "gram", label: "GRAM 颗粒度", defaultValue: 0.01, min: 0.00000001, max: ATOM_MAX, step: 0.000001, precision: 8, placeholder: "推荐0.01" }
];

const createDefaultAtomForm = () => ({ usdt: 0.01, usdc: 0.01, trx: 0.01, bnb: 0.00001, eth: 0.000001, gram: 0.01 });

const atomFieldMap = atomFieldConfigs.reduce((acc, field) => {
  acc[field.key] = field;
  return acc;
}, {} as Record<AtomKey, AtomFieldConfig>);

// 供模板 v-bind 使用，保证每个币种的边界、精度、步进一致
const atomInputProps = (key: AtomKey) => {
  const { min, max, step, precision, placeholder } = atomFieldMap[key];
  return { min, max, step, precision, placeholder };
};

const atomModalVisible = ref<boolean>(false);
const atomLoading = ref<boolean>(false);
const atomFormRef = ref();

const atomForm = reactive(createDefaultAtomForm());

const showAtomModal = async () => {
  try {
    const res = await getsConfAPI({
      keys: atomFieldConfigs.map(field => `atom_${field.key}`)
    });
    const conf = res?.data ?? {};
    atomFieldConfigs.forEach(field => {
      const value = toFiniteNumber(conf[`atom_${field.key}`]);
      // 配置缺失或非法（0/负数/非数字）时回退到推荐值
      atomForm[field.key] = value !== undefined && value > 0 ? value : field.defaultValue;
    });
  } catch (error) {
    console.error("获取支付颗粒度配置失败:", error);
    Message.warning("获取当前配置失败，使用默认值");
    Object.assign(atomForm, createDefaultAtomForm());
  }
  atomModalVisible.value = true;
};

const handleAtomSubmit = async () => {
  const invalidField = atomFieldConfigs.find(field => {
    const value = toFiniteNumber(atomForm[field.key]);
    return value === undefined || value < field.min || value > field.max;
  });
  if (invalidField) {
    Message.error(`${invalidField.label.replace(" 颗粒度", "")} 需在 ${invalidField.min} - ${invalidField.max} 之间`);
    return;
  }
  try {
    atomLoading.value = true;
    await setsConfAPI(
      atomFieldConfigs.map(field => ({
        key: `atom_${field.key}`,
        value: atomForm[field.key].toString()
      }))
    );
    Message.success("支付颗粒度设置成功");
    atomModalVisible.value = false;
  } catch (error) {
    console.error("设置支付颗粒度失败:", error);
    Message.error("设置失败");
  } finally {
    atomLoading.value = false;
  }
};

const handleAtomCancel = () => {
  atomModalVisible.value = false;
  atomFormRef.value?.resetFields();
  Object.assign(atomForm, createDefaultAtomForm());
};

getCommonTableList();
</script>

<style lang="scss" scoped>
.fiat-display {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.syntax-display {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;

  .syntax-value {
    font-weight: 500;
    color: $color-text-1;
    min-width: 56px;
    text-align: left;
    flex-shrink: 0;
  }

  .syntax-description {
    font-size: 12px;
    color: $color-text-3;
    font-style: italic;
    min-width: 0;
    overflow-wrap: anywhere;
  }
}

.syntax-prefix {
  color: $color-primary;
  font-weight: bold;
}

.edit-modal {
  :deep(.arco-modal-body) {
    padding: 16px 24px;
  }

  .syntax-tip {
    padding: 8px 12px;
    background: $color-fill-1;
    border: 1px solid $color-border-2;
    border-radius: 4px;
    font-size: 12px;
    margin-top: 8px;
  }
}

.sync-modal {
  :deep(.arco-modal-body) {
    padding: 16px 24px;
  }

  .sync-tip {
    padding: 6px 10px;
    background: $color-fill-1;
    border: 1px solid $color-border-2;
    border-radius: 4px;
    font-size: 11px;
    line-height: 1.4;
    margin-top: 8px;

    .sync-warning {
      color: $color-danger;
    }

    hr {
      margin: 6px 0 0 0;
      border: none;
      border-top: 1px solid $color-border-2;
    }
  }
}

.atom-modal {
  :deep(.arco-modal-body) {
    padding: 16px 24px;
  }

  .atom-tip {
    padding: 8px 12px;
    background: $color-fill-1;
    border: 1px solid $color-border-2;
    border-radius: 4px;
    font-size: 12px;
    margin-top: 8px;
  }
}
</style>