<!--
  商户端登录页面：账号密码登录，成功后保存 token 并跳转至商户工作台。
  版权归属：heimaopay
-->
<template>
  <div class="container">
    <div class="login_box">
      <div class="login_title">商户登录</div>
      <div class="login_title_desc">商户管理后台</div>

      <div class="form_item">
        <label class="form_label">账号</label>
        <input
          v-model.trim="form.account"
          class="form_input"
          type="text"
          placeholder="请输入账号"
          autocomplete="username"
        />
      </div>

      <div class="form_item">
        <label class="form_label">密码</label>
        <input
          v-model.trim="form.password"
          class="form_input"
          type="password"
          placeholder="请输入密码"
          autocomplete="current-password"
          @keyup.enter="handleLogin"
        />
      </div>

      <div v-if="errorMsg" class="form_error">{{ errorMsg }}</div>

      <button
        class="login_btn"
        :class="{ 'is-loading': loading }"
        :disabled="loading"
        @click="handleLogin"
      >
        {{ loading ? "登录中…" : "登录" }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";
import axios from "axios";
import { MERCHANT_TOKEN_KEY } from "@/api/merchant";

const router = useRouter();

const form = reactive({
  account: "",
  password: "",
});

const loading = ref(false);
const errorMsg = ref("");

// 提交登录：校验必填项、请求登录接口、保存 token 并跳转工作台
async function handleLogin() {
  if (loading.value) return;

  if (!form.account || !form.password) {
    errorMsg.value = "请输入账号和密码";
    return;
  }

  loading.value = true;
  errorMsg.value = "";

  try {
    const { data } = await axios.post("/api/merchant/auth/login", {
      username: form.account,
      password: form.password,
    });

    // 兼容常见响应结构：{ code, data: { token } } / { code, token }
    if (data?.code !== undefined && data.code !== 0 && data.code !== 200) {
      errorMsg.value = data?.message || data?.msg || "登录失败";
      return;
    }

    const token = data?.data?.token || data?.token;
    if (!token) {
      errorMsg.value = data?.message || data?.msg || "登录失败";
      return;
    }

    localStorage.setItem(MERCHANT_TOKEN_KEY, token);
    router.push("/merchant/home");
  } catch (err: any) {
    errorMsg.value =
      err?.response?.data?.message ||
      err?.response?.data?.msg ||
      "登录失败，请稍后重试";
  } finally {
    loading.value = false;
  }
}
</script>

<style lang="scss" scoped>
.container {
  position: relative;
  height: 100vh;
  background-color: $color-fill-2;

  .login_box {
    position: absolute;
    top: 50%;
    left: 50%;
    box-sizing: border-box;
    width: 360px;
    padding: 40px 30px 30px;
    background-color: #fff;
    border-radius: 4px;
    box-shadow: 0 0 8px 1px $color-fill-2;
    transform: translate(-50%, -50%);

    .login_title {
      margin-bottom: $margin-text;
      font-size: $font-size-title-2;
      color: $color-text-1;
    }

    .login_title_desc {
      margin-bottom: 28px;
      font-size: $font-size-body-1;
      color: $color-text-3;
    }

    .form_item {
      margin-bottom: 16px;

      .form_label {
        display: block;
        margin-bottom: 6px;
        font-size: $font-size-body-1;
        color: $color-text-2;
      }

      .form_input {
        box-sizing: border-box;
        width: 100%;
        height: 36px;
        padding: 0 12px;
        font-size: $font-size-body-1;
        color: $color-text-1;
        background-color: $color-fill-2;
        border: 1px solid transparent;
        border-radius: 4px;
        outline: none;
        transition: border-color 0.2s, background-color 0.2s;

        &::placeholder {
          color: $color-text-4;
        }

        &:focus {
          background-color: #fff;
          border-color: #165dff;
        }
      }
    }

    .form_error {
      margin-bottom: 12px;
      font-size: $font-size-body-1;
      color: #f53f3f;
    }

    .login_btn {
      width: 100%;
      height: 38px;
      font-size: $font-size-body-1;
      color: #fff;
      cursor: pointer;
      background-color: #165dff;
      border: none;
      border-radius: 4px;
      transition: opacity 0.2s;

      &:hover {
        opacity: 0.9;
      }

      &.is-loading {
        cursor: not-allowed;
        opacity: 0.6;
      }
    }
  }
}
</style>
