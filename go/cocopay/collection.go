package cocopay

import "context"

// GoodsInfo 物品信息
type GoodsInfo struct {
	SkuID   string `json:"sku_id,omitempty"` // 商品ID（留空由平台自动生成）
	SkuName string `json:"sku_name"`         // 商品名称
	Price   string `json:"price"`            // 单价，单位元，保留2位小数
	Num     int32  `json:"num"`              // 数量（>=1）
	SkuDesc string `json:"sku_desc"`         // 商品描述（终端用户购买的产品名称）
	SkuURL  string `json:"sku_url"`          // 商品详情页 URL（终端用户可直接访问的 H5/Web 页面，http/https）
}

// CreateCollectionOrderRequest 创建代收订单请求
type CreateCollectionOrderRequest struct {
	MchOrderNo    string       `json:"mch_order_no"`           // 商户订单号（幂等键，重复提交返回原订单）
	Currency      string       `json:"currency"`               // 币种：USD/HKD
	Amount        string       `json:"amount"`                 // 订单金额，单位元，保留2位小数
	PaymentMethod string       `json:"payment_method"`         // 支付方式：cashapp/paypal/googlepay/applepay/bank_card/debit_card
	Telephone     string       `json:"telephone,omitempty"`    // 付款人本机号码（纯数字字符串，可选）
	AreaCode      string       `json:"area_code,omitempty"`    // 手机区号（纯数字字符串，不带+）
	Email         string       `json:"email"`                  // 付款人邮箱（必填）
	ClientIP      string       `json:"client_ip"`              // 用户终端 IP（必填）
	NotifyURL     string       `json:"notify_url,omitempty"`   // 异步通知地址，为空用商户配置的 callback_url
	Extra         string       `json:"extra,omitempty"`        // 透传字段，回调原样返回
	MchUserID     string       `json:"mch_user_id"`            // 商户侧用户 ID（必填）
	DeviceID      string       `json:"device_id"`              // 用户设备 ID（必填，≤64 字符），用于交易风控与拒付追踪
	CardValid     string       `json:"card_valid,omitempty"`   // debit_card 必填，卡有效期 MM/YYYY
	RoutingCode   string       `json:"routing_code,omitempty"` // bank_card + USD/GBP 必填：USD=ACH路由号 GBP=Sort Code
	GoodsInfos    []*GoodsInfo `json:"goods_infos,omitempty"`  // 物品信息（可选），最多 50 条
}

// CreateCollectionOrderReply 创建代收订单响应
type CreateCollectionOrderReply struct {
	OrderNo    string `json:"order_no"`
	MchOrderNo string `json:"mch_order_no"`
	Status     int    `json:"status"`      // 见 CollectionState* 常量
	FailReason string `json:"fail_reason"` // 失败原因
	PayURL     string `json:"pay_url"`     // 收银台/支付链接，引导用户跳转完成支付
	Extra      string `json:"extra"`
}

// QueryCollectionOrderRequest 查询代收订单请求（order_no 与 mch_order_no 至少填一个）
type QueryCollectionOrderRequest struct {
	OrderNo    string `json:"order_no,omitempty"`
	MchOrderNo string `json:"mch_order_no,omitempty"`
}

// QueryCollectionOrderReply 查询代收订单响应（字段与异步通知统一）
type QueryCollectionOrderReply struct {
	MchNo                int64  `json:"mch_no"`
	OrderNo              string `json:"order_no"`
	MchOrderNo           string `json:"mch_order_no"`
	Currency             string `json:"currency"`
	OrderAmount          string `json:"order_amount"`       // 订单金额（字符串，保留 2 位小数）
	TransactionAmount    string `json:"transaction_amount"` // 实际支付金额（字符串，保留 2 位小数）
	State                string `json:"state"`              // 终态见 NotifyState* 常量；中间态为 init/pending_audit/pending/pending_risk
	FailReason           string `json:"fail_reason"`
	CompleteTime         int64  `json:"complete_time"` // 毫秒时间戳，仅成功时返回
	PayURL               string `json:"pay_url"`       // 仅支付中状态返回
	Extra                string `json:"extra"`
	PayAddress           string `json:"pay_address"`
	Network              string `json:"network"`
	AddressExpireSeconds int64  `json:"address_expire_seconds"`
	AddressExpireTime    int64  `json:"address_expire_time"` // Unix 毫秒时间戳
}

// CreateCollectionOrder 创建代收订单
func (c *Client) CreateCollectionOrder(ctx context.Context, req *CreateCollectionOrderRequest) (*CreateCollectionOrderReply, error) {
	reply := &CreateCollectionOrderReply{}
	if err := c.do(ctx, PathCollectionCreate, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}

// QueryCollectionOrder 查询代收订单
func (c *Client) QueryCollectionOrder(ctx context.Context, req *QueryCollectionOrderRequest) (*QueryCollectionOrderReply, error) {
	reply := &QueryCollectionOrderReply{}
	if err := c.do(ctx, PathCollectionQuery, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}
