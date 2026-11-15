/**
 * 商户端请求实例。
 * 与超管端（@/api）完全隔离：令牌独立存放于 merchant-token，
 * 401/403 时清理令牌并回到商户登录页，不触碰超管会话。
 */
import axios from "axios";
import { Message } from "@arco-design/web-vue";

export const MERCHANT_TOKEN_KEY = "merchant-token";

const merchantRequest = axios.create({ timeout: 15000 });

merchantRequest.interceptors.request.use((config) => {
  const token = localStorage.getItem(MERCHANT_TOKEN_KEY);
  if (token) config.headers.Authorization = token;

  return config;
});

merchantRequest.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error?.response?.status;
    if (status === 403 || status === 401) {
      localStorage.removeItem(MERCHANT_TOKEN_KEY);
      if (!window.location.hash.startsWith("#/merchant/login")) {
        Message.error("登录已失效，请重新登录");
        window.location.hash = "#/merchant/login";
      }
    } else {
      Message.error(error?.response?.data?.msg || "网络异常，请稍后重试");
    }

    return Promise.reject(error);
  }
);

export default merchantRequest;
