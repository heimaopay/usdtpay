import NProgress from "@/config/nprogress";
import pinia from "@/store/index";
import { createRouter, createWebHashHistory, createWebHistory } from "vue-router";
import { staticRoutes, notFoundAndNoPower } from "@/router/route.ts";
import { currentlyRoute } from "@/router/route-output";
import { storeToRefs } from "pinia";
import { useUserInfoStore } from "@/store/modules/user-info";
import { useRouteConfigStore } from "@/store/modules/route-config";
import { useRoutingMethod } from "@/hooks/useRoutingMethod";
import { MERCHANT_TOKEN_KEY } from "@/api/merchant";

/**
 * 创建vue的路由示例
 * @method createRouter(options: RouterOptions): Router
 * @link 参考：https://next.router.vuejs.org/zh/api/#createrouter
 */
const routerHistory = import.meta.env.VITE_ROUTER_MODE === "history" ? createWebHistory() : createWebHashHistory();
const router = createRouter({
  history: routerHistory,
  /**
   * 设置静态路由，其它的路由通过addRoute动态添加
   * 1、staticRoutes登录页、layout页、默认页面('/')
   * 2、notFoundAndNoPower 添加默认 401、500界面，防止提示 No match found for location with path 'xxx'
   * 3、后端控制路由中也需要添加 notFoundAndNoPower 401、500界面
   * 静态添加 notFoundAndNoPower 401、500界面将全屏显示
   * 如果要 notFoundAndNoPower 在layout容器展示，则需要移除静态添加并将其添加到缓存路由树
   */
  routes: [...staticRoutes, ...notFoundAndNoPower]
});

/**
 * 路由加载前需要判断用户是否登录
 * 1、去登录页，无token，放行
 * 2、没有token，直接重定向到登录页
 * 3、去登录页，有token，直接重定向到home页
 * 4、去非登录页，有token，用户信息是否存在，有则放行，否则重新获取路由信息、初始化路由
 * 注意：
 * 全局routeTree不能持久化缓存
 * 页面刷新会导致addRoute动态添加的路由失效，需要重新初始化路由
 */
router.beforeEach(async (to: any, _: any, next: any) => {
  NProgress.start(); // 开启进度条

  // 根路径（无 hash）跳转到商户登录页：SPA 入口承载所有 hash 深链接，
  // 这里只拦截 to.path === "/"，不影响 /#/merchant/login 等带 hash 的直达访问
  if (to.path === "/") {
    return next("/merchant/login");
  }

  // 商户端页面（/merchant/xxx）使用独立的商户令牌，不参与超管路由树初始化，
  // 否则未登录超管的商户会被强行跳去超管登录页。
  if (to.path.startsWith("/merchant/")) {
    if (to.path === "/merchant/login") return next();
    if (!localStorage.getItem(MERCHANT_TOKEN_KEY)) return next("/merchant/login");

    return next();
  }

  const store = useUserInfoStore(pinia);
  const routeStore = useRouteConfigStore(pinia);
  const { token } = storeToRefs(store);
  const { routeTree } = storeToRefs(routeStore);
  // console.log("去", to, "来自", _);
  // next()内部加了path等于跳转指定路由会再次触发router.beforeEach，内部无参数等于放行，不会触发router.beforeEach

  // 1、无token处理
  if (!token.value) {
    // 登录页直接放行，避免重定向到自身造成死循环
    if (to.path === "/login") return next();
    // 根目录或未匹配路径强制跳转登录页
    if (to.path === "/" || to.matched.length === 0) {
      return next("/login");
    }
    // 其他页面无token时同样跳转登录页
    return next("/login");
  }

  // 2、有token但去登录页 -> 重定向到首页
  if (to.path === "/login") {
    // 项目内的跳转，处理跳转路由高亮
    currentlyRoute(to);
    return next("/home");
  }

  // 3、去非登录页，有token，路由树是否存在，有则放行，否则重新获取路由信息、初始化路由
  // 判断路由是否获取，先获取账号信息和路由信息，添加路由后再跳转(页面刷新时触发)
  // 解决刷新页面404的问题
  if (!routeTree.value.length) {
    const routeStore = useRouteConfigStore(pinia);
    // 初始化失败标记：同一轮导航只尝试一次，杜绝"空 routeTree -> next 重入 -> 再初始化"死循环
    if (!routeStore.isInitializing) {
      try {
        // 获取账号信息
        await store.setAccount();
        // 获取路由信息
        await routeStore.initSetRouter();
      } catch (error: any) {
        // 初始化失败（网络异常/接口返回异常/空路由数据）：清除本地凭证并回登录页，绝不无限重试
        console.warn("路由初始化失败，请重新登录", error?.message);
        routeStore.resetRoute();
        store.logOut();
        NProgress.done();
        return next("/login");
      }

      // 初始化成功但路由树仍为空（后端返回空数据）：同样回登录页兜底
      if (!routeTree.value.length) {
        routeStore.resetRoute();
        store.logOut();
        NProgress.done();
        return next("/login");
      }

      // 普通路由需要添加query
      // 动态路由会自动匹配params
      return next({ path: to.path, query: to.query });
    }

    // isInitializing 为 true 说明上一轮初始化刚启动未完成，直接放行等待本轮结果
    return next();
  }

  // 获取外链路由的处理函数
  // 所有的路由正常放行，只不过额外判断是否是外链，如果是，则打开新窗口跳转外链
  // 外链的页面依旧正常打开，只不过不会参与缓存与tabs显示，符合路由跳转的直觉
  const { openExternalLinks } = useRoutingMethod();
  // 处理外链跳转
  openExternalLinks(to);
  // 项目内的跳转，处理跳转路由高亮
  currentlyRoute(to);
  // 动态路由添加过走这里，直接放行
  next();
});

// 路由跳转错误
router.onError((error: any) => {
  NProgress.done();
  console.warn("路由错误", error.message);
});

// 路由加载后
router.afterEach(() => {
  NProgress.done();
});

export default router;
