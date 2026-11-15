import { HOME_PATH } from "@/config/index";
import Layout from "@/layout/index.vue";
/**
 * 璺敱path璺緞涓庢枃浠跺す鍚嶇О鐩稿悓锛屾壘鏂囦欢鍙互娴忚鍣ㄥ湴鍧€蹇€熸煡鎵撅紝鏂逛究瀹氫綅鏂囦欢
 *
 * 璺敱meta瀵硅薄鍙傛暟锛屾垜浠€氬父灏嗗睘鎬ф斁鍒癿eta瀵硅薄涓?
 * meta: {
 *   title:     鑿滃崟鏍忎互鍙?tabsView 鏍忋€佽彍鍗曟悳绱㈠悕绉帮紙鍥介檯鍖栵級
 *   hide:      鏄惁闅愯棌姝よ矾鐢憋紝涓嶄細鏄剧ず鍦ㄨ彍鍗曟爲锛屽彲浠ヨ闂?
 *   disable:   鏄惁鍋滅敤锛屼笉浼氭樉绀哄湪鑿滃崟鏍戯紝涓斾笉鍙闂?
 *   keepAlive: 鏄惁缂撳瓨缁勪欢鐘舵€?
 *   affix:     鏄惁鍥哄畾鍦?tabsView 鏍忎笂
 *   link:      鏄惁鏄秴閾炬帴鑿滃崟锛屽紑鍚閾炬潯浠讹細1銆?link锛氶摼鎺ュ湴鍧€涓嶄负绌? 2銆乮frame: false
 *   iframe:    鏄惁鍐呭祵绐楀彛锛屽紑鍚潯浠讹細1銆乮frame锛歵rue  2銆乴ink锛氶摼鎺ュ湴鍧€涓嶄负绌?
 *   roles:     褰撳墠璺敱鏉冮檺琛ㄧず锛屽彇瑙掕壊绠＄悊銆傝矾鐢辨帶鍒舵樉绀恒€侀殣钘忋€?瓒呯骇绠＄悊鍛橈細admin锛涙櫘閫氳鑹诧細common
 *   icon:      鑿滃崟銆乼absView 鍥炬爣绛?
 *   svgIcon:   svg鍥炬爣
 *   sort:      鑿滃崟椤哄簭
 * }
 */

/**
 * 闈欐€佽矾鐢?锛堥粯璁よ矾鐢憋級
 * 姝よ矾鐢变笉瑕佸姩锛岀敤浜庡仛闈欐€佽矾鐢卞畾鍚戯紝濡傛灉瑕佹坊鍔犺矾鐢憋紝璇峰湪 `layout-children` 涓坊鍔?
 * @description 鍓嶇鎺у埗璺敱 鐩存帴鏀?mock/_data/system_menu 涓殑璺敱锛屽悗绔帶鍒跺垯涓嶉渶瑕?
 * @returns 杩斿洖璺敱鑿滃崟鏁版嵁
 */
export const staticRoutes = [
  {
    path: "/",
    redirect: HOME_PATH
  },
  {
    path: "/login",
    name: "login",
    component: () => import("@/views/login/login.vue"),
    meta: {
      title: "login"
    }
  },
  {
    path: "/merchant/login",
    name: "merchant-login",
    component: () => import("@/views/merchant/login.vue"),
    meta: {
      title: "merchant-login",
      requiresAuth: false
    }
  },
  {
    path: "/merchant/home",
    name: "merchant-home",
    component: () => import("@/views/merchant/home.vue"),
    meta: {
      title: "merchant-home",
      requiresAuth: true
    }
  },
  {
    path: "/merchant/order",
    name: "merchant-order",
    component: () => import("@/views/merchant/order.vue"),
    meta: {
      title: "merchant-order",
      requiresAuth: true
    }
  },
  {
    path: "/merchant/api",
    name: "merchant-api",
    component: () => import("@/views/merchant/api.vue"),
    meta: {
      title: "merchant-api",
      requiresAuth: true
    }
  },
  {
    path: "/layout",
    name: "layout",
    redirect: HOME_PATH,
    component: Layout, // 瀹瑰櫒甯冨眬-椤跺眰璺敱
    // 浜岀骇璺敱-涓昏娓叉煋椤甸潰
    children: []
  }
  /**
   * 鎻愮ず锛氬啓鍦ㄨ繖閲岀殑涓哄叏灞忕晫闈紝涓嶅缓璁啓鍦ㄨ繖閲岄潪鍏ㄥ睆鐣岄潰锛岃鍐欏湪 layout.children 璺敱鏁扮粍涓?
   *
   */
];

/**
 * 瀹氫箟401銆?04銆?00鐣岄潰
 * 401鏃犳潈闄?
 * 404椤甸潰涓嶅瓨鍦?
 * 500缃戠粶鏂紑
 * @link 鍙傝€冿細https://router.vuejs.org/zh/guide/essentials/history-mode.html#netlify
 */
export const notFoundAndNoPower = [
  {
    path: "/401", // 鏃犳潈闄愶紝璺宠浆401
    name: "no-access",
    component: () => import("@/views/error/401.vue"),
    meta: {
      title: "no-access",
      hide: true
    }
  },
  {
    path: "/500", // 鏃犵綉缁?娴忚鍣ㄧ绾?
    name: "no-network",
    component: () => import("@/views/error/500.vue"),
    meta: {
      title: "no-network",
      hide: true
    }
  },
  {
    path: "/:path(.*)*", // 鍖归厤浠绘剰璺敱锛屽厹搴曪紝鏈壘鍒伴〉闈㈢殑鏃跺€欒烦杞椤甸潰
    name: "not-found",
    component: () => import("@/views/error/404.vue"),
    meta: {
      title: "not-found",
      hide: true
    }
  }
];

