<!--
  商户端页面外壳：顶部品牌栏 + 导航 + 商户号 + 退出登录。
  各商户页面通过 <merchant-shell active="home"> 包裹内容。
  版权归属：heimaopay
-->
<template>
  <div class="m-shell">
    <header class="m-header">
      <div class="m-header-inner">
        <div class="m-brand">
          <span class="m-logo">H</span>
          <span class="m-brand-text">heimaopay</span>
          <span class="m-brand-sub">商户中心</span>
        </div>

        <nav class="m-nav">
          <a
            v-for="item in menus"
            :key="item.key"
            class="m-nav-item"
            :class="{ 'is-active': active === item.key }"
            @click="go(item.path)"
          >
            {{ item.label }}
          </a>
        </nav>

        <div class="m-user">
          <span class="m-mch" :title="mchNo">{{ mchNo || "—" }}</span>
          <a-button size="mini" type="text" @click="handleLogout">退出登录</a-button>
        </div>
      </div>
    </header>

    <main class="m-main">
      <div class="m-content">
        <slot />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import merchantRequest, { MERCHANT_TOKEN_KEY } from "@/api/merchant";

defineProps<{ active?: string }>();

const router = useRouter();
const mchNo = ref("");

const menus = [
  { key: "home", label: "工作台", path: "/merchant/home" },
  { key: "order", label: "交易订单", path: "/merchant/order" },
  { key: "api", label: "对接设置", path: "/merchant/api" }
];

const go = (path: string) => router.push(path);

const handleLogout = async () => {
  try {
    await merchantRequest.get("/api/merchant/auth/logout");
  } catch (e) {
    // 令牌可能已失效，忽略错误继续本地登出
  }
  localStorage.removeItem(MERCHANT_TOKEN_KEY);
  router.push("/merchant/login");
};

onMounted(async () => {
  try {
    const { data } = await merchantRequest.get("/api/merchant/auth/info");
    mchNo.value = data?.data?.mch_no || "";
  } catch (e) {
    // 未登录时由请求拦截器统一跳转
  }
});
</script>

<style scoped>
.m-shell {
  min-height: 100vh;
  background-color: #f2f4f8;
}

.m-header {
  position: sticky;
  top: 0;
  z-index: 10;
  background-color: #fff;
  border-bottom: 1px solid #e9edf5;
}

.m-header-inner {
  display: flex;
  align-items: center;
  gap: 32px;
  max-width: 1180px;
  height: 58px;
  padding: 0 24px;
  margin: 0 auto;
}

.m-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  color: #1f2430;
}

.m-logo {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  font-size: 13px;
  color: #fff;
  background: linear-gradient(135deg, #165dff, #4d7cff);
  border-radius: 7px;
}

.m-brand-sub {
  padding-left: 8px;
  font-size: 12px;
  font-weight: 400;
  color: #8a93a6;
  border-left: 1px solid #e3e8f2;
}

.m-nav {
  display: flex;
  flex: 1;
  gap: 4px;
}

.m-nav-item {
  padding: 6px 12px;
  font-size: 14px;
  color: #4e5969;
  cursor: pointer;
  border-radius: 6px;
  transition: background-color 0.15s, color 0.15s;
}

.m-nav-item:hover {
  color: #165dff;
  background-color: #f2f6ff;
}

.m-nav-item.is-active {
  font-weight: 600;
  color: #165dff;
  background-color: #eaf1ff;
}

.m-user {
  display: flex;
  align-items: center;
  gap: 10px;
}

.m-mch {
  max-width: 160px;
  overflow: hidden;
  font-family: ui-monospace, Consolas, monospace;
  font-size: 13px;
  color: #4e5969;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-main {
  padding: 20px 24px 48px;
}

.m-content {
  max-width: 1180px;
  margin: 0 auto;
}
</style>
