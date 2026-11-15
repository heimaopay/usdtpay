// Copyright (c) 2026 heimaopay. All rights reserved.

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/admin"
)

// adminInit 超管端路由组：按资源前缀分组注册 conf / wallet / order / rate / dashboard /
// merchant / merchant/user / upstream 各管理接口，均需超管登录鉴权。
func adminInit(e *gin.Engine) {
	var confRtr = e.Group("/api/conf")
	var confHdr = new(admin.Conf)
	{
		GetRegister(confRtr, "/rpc", true, confHdr.Rpc)
		PostRegister(confRtr, "/set", true, confHdr.Set)
		PostRegister(confRtr, "/get", true, confHdr.Get)
		PostRegister(confRtr, "/del", true, confHdr.Del)
		PostRegister(confRtr, "/gets", true, confHdr.Gets)
		PostRegister(confRtr, "/sets", true, confHdr.Sets)
		PostRegister(confRtr, "/notifier", true, confHdr.Notifier)
		PostRegister(confRtr, "/notifier_test", true, confHdr.NotifierTest)
		PostRegister(confRtr, "/checkout_list", true, confHdr.CheckoutList)
		PostRegister(confRtr, "/reset_api_auth_token", true, confHdr.ResetApiAuthToken)
	}

	var walletRtr = e.Group("/api/wallet")
	var walletHdr = new(admin.Wallet)
	{
		PostRegister(walletRtr, "/add", true, walletHdr.Add)
		PostRegister(walletRtr, "/list", true, walletHdr.List)
		PostRegister(walletRtr, "/mod", true, walletHdr.Mod)
		PostRegister(walletRtr, "/del", true, walletHdr.Del)
	}

	var orderRtr = e.Group("/api/order")
	var orderHdr = new(admin.Order)
	{
		PostRegister(orderRtr, "/list", true, orderHdr.List)
		PostRegister(orderRtr, "/create", true, orderHdr.Create)
		PostRegister(orderRtr, "/detail", true, orderHdr.Detail)
		PostRegister(orderRtr, "/paid", true, orderHdr.Paid)
		PostRegister(orderRtr, "/manual_notify", true, orderHdr.ManualNotify)
		PostRegister(orderRtr, "/cancel", true, orderHdr.Cancel)
		PostRegister(orderRtr, "/del", true, orderHdr.Del)
	}

	var rateRtr = e.Group("/api/rate")
	var rateHdr = new(admin.Rate)
	{
		PostRegister(rateRtr, "/list", true, rateHdr.List)
		PostRegister(rateRtr, "/syntax", true, rateHdr.Syntax)
		PostRegister(rateRtr, "/set_syntax", true, rateHdr.SetSyntax)
		PostRegister(rateRtr, "/sync", true, rateHdr.Sync)
	}

	var dashboardRtr = e.Group("/api/dashboard")
	var dashboardHdr = new(admin.Dashboard)
	{
		PostRegister(dashboardRtr, "/home", true, dashboardHdr.Home)
	}

	var merchantRtr = e.Group("/api/merchant")
	var merchantHdr = new(admin.Merchant)
	{
		PostRegister(merchantRtr, "/add", true, merchantHdr.Add)
		PostRegister(merchantRtr, "/list", true, merchantHdr.List)
		PostRegister(merchantRtr, "/mod", true, merchantHdr.Mod)
		PostRegister(merchantRtr, "/del", true, merchantHdr.Del)
		PostRegister(merchantRtr, "/options", true, merchantHdr.Options)
	}

	// ====== 新增：分配商户登录账号 ======
	var merchantUserRtr = e.Group("/api/merchant/user")
	var merchantUserHdr = new(admin.MerchantUser)
	{
		PostRegister(merchantUserRtr, "/add", true, merchantUserHdr.Create)
	}
	// ====================================

	var upstreamRtr = e.Group("/api/upstream")
	var upstreamHdr = new(admin.Upstream)
	{
		PostRegister(upstreamRtr, "/add", true, upstreamHdr.Add)
		PostRegister(upstreamRtr, "/list", true, upstreamHdr.List)
		PostRegister(upstreamRtr, "/mod", true, upstreamHdr.Mod)
		PostRegister(upstreamRtr, "/del", true, upstreamHdr.Del)
	}
}