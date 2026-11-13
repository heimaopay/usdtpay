import axios from "@/api";

export const getMerchantListAPI = (data: any) => {
  return axios({ url: "/api/merchant/list", method: "post", data });
};

export const addMerchantAPI = (data: any) => {
  return axios({ url: "/api/merchant/add", method: "post", data });
};

export const modMerchantAPI = (data: any) => {
  return axios({ url: "/api/merchant/mod", method: "post", data });
};

export const delMerchantAPI = (data: any) => {
  return axios({ url: "/api/merchant/del", method: "post", data });
};

// 商户表单的「绑定上游通道」下拉选项：仅返回 id / code / name
export const getMerchantOptionsAPI = (data: any = {}) => {
  return axios({ url: "/api/merchant/options", method: "post", data });
};
