package cocopay

import "context"

// CreateCryptoCollectionOrderRequest 创建虚拟币代收订单请求
type CreateCryptoCollectionOrderRequest struct {
	MchOrderNo string       `json:"mch_order_no"`
	Currency   string       `json:"currency"` // USDT/USDC
	Network    string       `json:"network"`  // TRC20/BEP20/ERC20
	Amount     string       `json:"amount"`   // 订单金额，保留 2 位小数
	ClientIP   string       `json:"client_ip"`
	NotifyURL  string       `json:"notify_url,omitempty"`
	Extra      string       `json:"extra,omitempty"`
	MchUserID  string       `json:"mch_user_id,omitempty"`
	DeviceID   string       `json:"device_id,omitempty"` // 是否必填取决于商户配置
	GoodsInfos []*GoodsInfo `json:"goods_infos,omitempty"`
}

// CreateCryptoCollectionOrderReply 创建虚拟币代收订单响应
type CreateCryptoCollectionOrderReply struct {
	OrderNo              string `json:"order_no"`
	MchOrderNo           string `json:"mch_order_no"`
	Status               int    `json:"status"`
	FailReason           string `json:"fail_reason"`
	PayURL               string `json:"pay_url"` // 兼容字段；动态地址场景请使用 PayAddress
	Extra                string `json:"extra"`
	PayAddress           string `json:"pay_address"`
	Network              string `json:"network"`
	Currency             string `json:"currency"`
	AddressExpireSeconds int64  `json:"address_expire_seconds"`
	AddressExpireTime    int64  `json:"address_expire_time"` // Unix 毫秒时间戳
}

// QueryCryptoCollectionOrderRequest 查询虚拟币代收订单请求
type QueryCryptoCollectionOrderRequest struct {
	OrderNo    string `json:"order_no,omitempty"`
	MchOrderNo string `json:"mch_order_no,omitempty"`
}

// QueryCryptoCollectionOrderReply 查询虚拟币代收订单响应
type QueryCryptoCollectionOrderReply struct {
	OrderNo              string `json:"order_no"`
	MchOrderNo           string `json:"mch_order_no"`
	Currency             string `json:"currency"`
	Network              string `json:"network"`
	Amount               string `json:"amount"`
	PayedAmount          string `json:"payed_amount"`
	Status               int    `json:"status"`
	FailReason           string `json:"fail_reason"`
	CompleteTime         int64  `json:"complete_time"`
	PayURL               string `json:"pay_url"`
	Extra                string `json:"extra"`
	MchNo                int64  `json:"mch_no"`
	OrderAmount          string `json:"order_amount"`
	TransactionAmount    string `json:"transaction_amount"`
	State                string `json:"state"`
	PayAddress           string `json:"pay_address"`
	AddressExpireSeconds int64  `json:"address_expire_seconds"`
	AddressExpireTime    int64  `json:"address_expire_time"`
}

// CreateCryptoPayOutOrderRequest 创建虚拟币代付订单请求
type CreateCryptoPayOutOrderRequest struct {
	MchOrderNo string `json:"mch_order_no"`
	Amount     string `json:"amount"`
	Currency   string `json:"currency"` // USDT/USDC
	Network    string `json:"network"`  // TRC20/BEP20/ERC20
	Account    string `json:"account"`  // 收款钱包地址
	NotifyURL  string `json:"notify_url,omitempty"`
	Extra      string `json:"extra,omitempty"`
}

// CreateCryptoPayOutOrderReply 创建虚拟币代付订单响应
type CreateCryptoPayOutOrderReply struct {
	OrderNo    string `json:"order_no"`
	MchOrderNo string `json:"mch_order_no"`
	Status     int    `json:"status"`
	FailReason string `json:"fail_reason"`
	Extra      string `json:"extra"`
	Network    string `json:"network"`
	Currency   string `json:"currency"`
	Account    string `json:"account"`
}

// QueryCryptoPayOutOrderRequest 查询虚拟币代付订单请求
type QueryCryptoPayOutOrderRequest struct {
	OrderNo    string `json:"order_no,omitempty"`
	MchOrderNo string `json:"mch_order_no,omitempty"`
}

// QueryCryptoPayOutOrderReply 查询虚拟币代付订单响应
type QueryCryptoPayOutOrderReply struct {
	MchNo             string `json:"mch_no"`
	MchOrderNo        string `json:"mch_order_no"`
	OrderNo           string `json:"order_no"`
	Status            int    `json:"status"`
	Currency          string `json:"currency"`
	Network           string `json:"network"`
	CompleteTime      int64  `json:"complete_time"`
	FailReason        string `json:"fail_reason"`
	Extra             string `json:"extra"`
	OrderAmount       string `json:"order_amount"`
	TransactionAmount string `json:"transaction_amount"`
	State             string `json:"state"`
	Account           string `json:"account"`
}

// CreateCryptoCollectionOrder 创建虚拟币代收订单
func (c *Client) CreateCryptoCollectionOrder(ctx context.Context, req *CreateCryptoCollectionOrderRequest) (*CreateCryptoCollectionOrderReply, error) {
	reply := &CreateCryptoCollectionOrderReply{}
	if err := c.do(ctx, PathCryptoCollectionCreate, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}

// QueryCryptoCollectionOrder 查询虚拟币代收订单
func (c *Client) QueryCryptoCollectionOrder(ctx context.Context, req *QueryCryptoCollectionOrderRequest) (*QueryCryptoCollectionOrderReply, error) {
	reply := &QueryCryptoCollectionOrderReply{}
	if err := c.do(ctx, PathCryptoCollectionQuery, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}

// CreateCryptoPayOutOrder 创建虚拟币代付订单
func (c *Client) CreateCryptoPayOutOrder(ctx context.Context, req *CreateCryptoPayOutOrderRequest) (*CreateCryptoPayOutOrderReply, error) {
	reply := &CreateCryptoPayOutOrderReply{}
	if err := c.do(ctx, PathCryptoPayOutCreate, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}

// QueryCryptoPayOutOrder 查询虚拟币代付订单
func (c *Client) QueryCryptoPayOutOrder(ctx context.Context, req *QueryCryptoPayOutOrderRequest) (*QueryCryptoPayOutOrderReply, error) {
	reply := &QueryCryptoPayOutOrderReply{}
	if err := c.do(ctx, PathCryptoPayOutQuery, req, reply); err != nil {
		return nil, err
	}
	return reply, nil
}
