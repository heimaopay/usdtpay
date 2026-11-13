<template>
  <a-button type="primary" @click="openModal">
    <template #icon><icon-cloud /></template>
    C2C 汇率源
  </a-button>

  <a-modal
    v-model:visible="visible"
    title="C2C 汇率源配置"
    :on-before-ok="save"
    :ok-loading="loading"
    :width="dialogWidth('640px')"
  >
    <a-form :model="form" layout="vertical">
      <a-form-item label="汇率来源（选择 C2C 后，定时任务才会追加同步 C2C 报价）">
        <a-select v-model="form.source" style="width: 100%">
          <a-option value="coingecko" label="CoinGecko（默认，仅官方行情）" />
          <a-option value="c2c" label="C2C（CoinGecko + 补充 USDT/CNY 报价）" />
        </a-select>
      </a-form-item>

      <a-row :gutter="12">
        <a-col :xs="24" :sm="12">
          <a-form-item label="启用的交易所（抓取开关）">
            <a-select v-model="form.exchanges" multiple allow-clear placeholder="默认：欧意 OKX + 币安 Binance" style="width: 100%">
              <a-option v-for="item in exchangeOptions" :key="item.value" :value="item.value" :label="item.label" />
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="12">
          <a-form-item label="启用的支付方式">
            <a-select v-model="form.pays" multiple allow-clear placeholder="默认：支付宝" style="width: 100%">
              <a-option v-for="item in payOptions" :key="item.value" :value="item.value" :label="item.label" />
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>

      <a-row :gutter="12">
        <a-col :xs="24" :sm="12">
          <a-form-item label="信誉商家最低完成率（0~1）">
            <a-input-number v-model="form.minFinishRate" :min="0" :max="1" :step="0.01" :precision="2" style="width: 100%" />
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="12">
          <a-form-item label="信誉商家最低成交笔数（0 不限制）">
            <a-input-number v-model="form.minOrders" :min="0" :max="1000000" :precision="0" style="width: 100%" />
          </a-form-item>
        </a-col>
      </a-row>

      <a-row :gutter="12">
        <a-col :xs="24" :sm="12">
          <a-form-item label="多源汇总方式">
            <a-select v-model="form.combine" style="width: 100%">
              <a-option value="min" label="最低价 min" />
              <a-option value="max" label="最高价 max" />
              <a-option value="avg" label="平均价 avg" />
              <a-option value="first" label="优先交易所 first" />
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="12">
          <a-form-item label="优先交易所（first 模式生效）">
            <a-select v-model="form.exchange" :disabled="form.combine !== 'first'" style="width: 100%">
              <a-option v-for="item in exchangeOptions" :key="item.value" :value="item.value" :label="item.label" />
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>

      <a-form-item label="汇率同步间隔（分钟）">
        <a-input-number v-model="form.syncMinutes" :min="10" :max="1440" :precision="0" style="width: 100%" />
      </a-form-item>

      <a-divider orientation="center">取价档位（每个交易所 / 支付方式取第几档）</a-divider>
      <a-row :gutter="12">
        <a-col v-for="item in rankItems" :key="item.key" :xs="12" :sm="8">
          <a-form-item :label="item.label">
            <a-input-number v-model="form.ranks[item.key]" :min="1" :max="50" :precision="0" style="width: 100%" />
          </a-form-item>
        </a-col>
      </a-row>

      <div class="c2c-tip">
        <a-typography-text type="secondary">
          <icon-info-circle style="margin-right: 4px" />
          配置通过 /api/conf/gets 读取、/api/conf/sets 保存；同步间隔与「同步配置」共用 rate_sync_interval。<br />
          汇率来源选择 C2C 后，定时任务会在每次 CoinGecko 同步后追加写入一条 C2C 的 USDT/CNY 报价，
          其它币对与已有的 CoinGecko 记录保持不变；C2C 抓取失败时自动沿用本轮 CoinGecko 汇率。
        </a-typography-text>
      </div>
    </a-form>
  </a-modal>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { Message } from "@arco-design/web-vue";
import { getsConfAPI, setsConfAPI } from "@/api/modules/conf/index";
import { useLayoutModel } from "@/hooks/useLayoutModel";

const { dialogWidth } = useLayoutModel();

const exchangeOptions = [
  { value: "okx", label: "欧意 OKX" },
  { value: "binance", label: "币安 Binance" },
  { value: "htx", label: "火币 HTX" }
];
const payOptions = [
  { value: "wechat", label: "微信" },
  { value: "alipay", label: "支付宝" },
  { value: "bank", label: "银行卡" }
];

const baseKeys = [
  "rate_source",
  "rate_c2c_enabled_exchanges",
  "rate_c2c_pay_enabled",
  "rate_c2c_min_finish_rate",
  "rate_c2c_min_orders",
  "rate_c2c_combine",
  "rate_c2c_exchange",
  "rate_sync_interval"
];

const rankItems = computed(() => {
  const items: Array<{ key: string; label: string }> = [];
  for (const ex of exchangeOptions) {
    for (const pay of payOptions) {
      items.push({ key: `rate_c2c_rank_${ex.value}_${pay.value}`, label: `${ex.label} / ${pay.label}` });
    }
  }
  return items;
});

const defaultRanks = () => {
  const ranks: Record<string, number> = {};
  for (const item of rankItems.value) ranks[item.key] = 1;
  return ranks;
};

const visible = ref(false);
const loading = ref(false);
const form = ref({
  source: "coingecko",
  exchanges: ["okx", "binance"],
  pays: ["alipay"],
  minFinishRate: 0.9,
  minOrders: 0,
  combine: "min",
  exchange: "okx",
  syncMinutes: 60,
  ranks: defaultRanks()
});

const splitList = (raw: any, fallback: string[]) => {
  if (typeof raw !== "string" || raw.trim() === "") return fallback;
  return raw
    .split(",")
    .map(s => s.trim().toLowerCase())
    .filter(Boolean);
};

const openModal = async () => {
  form.value = {
    source: "coingecko",
    exchanges: ["okx", "binance"],
    pays: ["alipay"],
    minFinishRate: 0.9,
    minOrders: 0,
    combine: "min",
    exchange: "okx",
    syncMinutes: 60,
    ranks: defaultRanks()
  };

  try {
    const res = await getsConfAPI({ keys: [...baseKeys, ...rankItems.value.map(i => i.key)] });
    const data = res?.data || {};
    form.value.source = ["coingecko", "c2c"].includes(data.rate_source) ? data.rate_source : "coingecko";
    form.value.exchanges = splitList(data.rate_c2c_enabled_exchanges, ["okx", "binance"]);
    form.value.pays = splitList(data.rate_c2c_pay_enabled, ["alipay"]);
    form.value.minFinishRate = Number(data.rate_c2c_min_finish_rate) || 0.9;
    form.value.minOrders = Number(data.rate_c2c_min_orders) || 0;
    form.value.combine = ["min", "max", "avg", "first"].includes(data.rate_c2c_combine) ? data.rate_c2c_combine : "min";
    form.value.exchange = exchangeOptions.some(e => e.value === data.rate_c2c_exchange) ? data.rate_c2c_exchange : "okx";
    const seconds = Number(data.rate_sync_interval);
    form.value.syncMinutes = seconds > 0 ? Math.min(1440, Math.max(10, Math.round(seconds / 60))) : 60;
    for (const item of rankItems.value) {
      const rank = Number(data[item.key]);
      form.value.ranks[item.key] = Number.isInteger(rank) && rank >= 1 ? Math.min(rank, 50) : 1;
    }
  } catch (error) {
    console.error("读取 C2C 汇率配置失败:", error);
    Message.warning("读取 C2C 汇率配置失败，已显示默认值");
  }

  visible.value = true;
};

const save = async (): Promise<boolean> => {
  if (form.value.exchanges.length === 0) {
    Message.error("请至少启用一个交易所");
    return false;
  }
  if (form.value.pays.length === 0) {
    Message.error("请至少启用一个支付方式");
    return false;
  }

  loading.value = true;
  try {
    const payload: Array<{ key: string; value: string }> = [
      { key: "rate_source", value: form.value.source },
      { key: "rate_c2c_enabled_exchanges", value: form.value.exchanges.join(",") },
      { key: "rate_c2c_pay_enabled", value: form.value.pays.join(",") },
      { key: "rate_c2c_min_finish_rate", value: String(form.value.minFinishRate) },
      { key: "rate_c2c_min_orders", value: String(form.value.minOrders) },
      { key: "rate_c2c_combine", value: form.value.combine },
      { key: "rate_c2c_exchange", value: form.value.exchange },
      { key: "rate_sync_interval", value: String(form.value.syncMinutes * 60) }
    ];
    for (const item of rankItems.value) {
      payload.push({ key: item.key, value: String(form.value.ranks[item.key] || 1) });
    }

    await setsConfAPI(payload);
    Message.success("C2C 汇率源配置已保存");
    return true;
  } catch (error: any) {
    console.error("保存 C2C 汇率配置失败:", error);
    if (!error?.code) Message.error("保存失败，请稍后重试");
    return false;
  } finally {
    loading.value = false;
  }
};
</script>

<style lang="scss" scoped>
.c2c-tip {
  padding: 8px 12px;
  background: $color-fill-1;
  border: 1px solid $color-border-2;
  border-radius: 4px;
  font-size: 12px;
  line-height: 1.7;
}
</style>
