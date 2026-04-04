package model

type User struct {
	ID int64 `json:"id" gorm:"column:id;primaryKey;type:bigint"`
	TimeModel

	// 基础信息
	Username string `json:"username" gorm:"column:username;type:varchar(255);not null;uniqueIndex;comment:用户名"`
	Password string `json:"-" gorm:"column:password;type:varchar(255);not null;comment:密码"` // json:"-" 防止泄露
	Email    string `json:"email" gorm:"column:email;type:varchar(255);uniqueIndex;comment:邮箱"`
	Phone    string `json:"phone" gorm:"column:phone;type:varchar(20);comment:手机号"`
	Role     int    `json:"role" gorm:"column:role;type:tinyint;default:0;comment:权限等级"`

	// 个人信息
	Avatar string `json:"avatar" gorm:"column:avatar;type:varchar(255);comment:头像URL"`
	Bio    string `json:"bio" gorm:"column:bio;type:varchar(500);comment:个人简介"`

	// 登录状态（仅服务端使用，json 忽略或按需暴露）
	ClientIp      string `json:"-" gorm:"column:client_ip;type:varchar(50);comment:客户端IP"`
	ClientPort    string `json:"-" gorm:"column:client_port;type:varchar(20);comment:客户端端口"`
	DeviceInfo    string `json:"-" gorm:"column:device_info;type:varchar(255);comment:设备信息"`
	LoginTime     int64  `json:"-" gorm:"column:login_time;type:bigint;comment:登录时间"`
	HeartbeatTime int64  `json:"-" gorm:"column:heartbeat_time;type:bigint;comment:心跳时间"`
	LoginOutTime  int64  `json:"-" gorm:"column:login_out_time;type:bigint;comment:登出时间"`
	IsLogout      bool   `json:"-" gorm:"column:is_logout;type:tinyint(1);default:0;comment:是否登出"`
}

func (User) TableName() string {
	return "user"
}
