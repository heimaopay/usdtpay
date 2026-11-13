import axios from "@/api";

export const getUpstreamListAPI = (data: any) => {
  return axios({ url: "/api/upstream/list", method: "post", data });
};

export const addUpstreamAPI = (data: any) => {
  return axios({ url: "/api/upstream/add", method: "post", data });
};

export const modUpstreamAPI = (data: any) => {
  return axios({ url: "/api/upstream/mod", method: "post", data });
};

export const delUpstreamAPI = (data: any) => {
  return axios({ url: "/api/upstream/del", method: "post", data });
};
