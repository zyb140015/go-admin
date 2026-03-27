package service

// 登录请求参数
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// 登陆成功token结构体
type LoginPasswordReply struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

//  获取管理员列表参数结构体

type GetUserListRequest struct {
	*QueryRequest
}

// 获取管理员列表返回结构体
type QueryRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"pageSize"`
	Keyword  string `json:"keyword" form:"keyword"`
}

// 返回管理员信息结构体
type GetUserListReply struct {
	Id        int      `json:"id"`
	Username  string   `json:"username"`
	Phone     string   `json:"phone"`
	Avatar    string   `json:"avatar"`
	RoleIds   []int    `json:"role_ids" gorm:"-"`
	RoleNames []string `json:"role_names" gorm:"-"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// 接受添加管理员结构体
type AddUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Remark   string `json:"remark"`
	RoleIds  []int  `json:"role_ids" binding:"required"`
}

// 获取管理员详情
type GetUserDetailRequest struct {
	Id int `json:"id" binding:"required"`
	AddUserRequest
}

// 编辑管理人员
type EditUserRequest struct {
	Id int `json:"id" binding:"required"`
	AddUserRequest
}

type UserProfileReply struct {
	Id        int    `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Avatar    string `json:"avatar"`
	Sex       string `json:"sex"`
	IsAdmin   int    `json:"is_admin"`
	CreatedAt string `json:"created_at"`
}

type UpdateProfileRequest struct {
	Username string `json:"username" binding:"required"`
	Avatar   string `json:"avatar"`
	Sex      string `json:"sex"`
}

type SendEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type UpdateProfileEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

type UpdateProfilePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// 获取角色列表查询参数
type GetRoleListRequest struct {
	*QueryRequest
}

type GetRoleListReply struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	IsAdmin   int    `json:"is_admin"`
	Sort      int    `json:"sort"`
	Remark    string `json:"remark"`
	MenuIds   []int  `json:"menu_ids" gorm:"-"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AddRoleRequest struct {
	Name    string `json:"name" binding:"required"`
	IsAdmin int    `json:"is_admin"`
	Sort    int    `json:"sort"`
	Remark  string `json:"remark"`
	MenuIds []int  `json:"menu_ids"`
}

type EditRoleRequest struct {
	Id int `json:"id" binding:"required"`
	AddRoleRequest
}

type GetMenuListRequest struct {
	*QueryRequest
	Platform string `json:"platform" form:"platform"`
}

type GetMenuListReply struct {
	Id            int    `json:"id"`
	Name          string `json:"name"`
	ParentId      int    `json:"parent_id"`
	Path          string `json:"path"`
	WebIcon       string `json:"web_icon"`
	Sort          int    `json:"sort"`
	Level         int    `json:"level"`
	ComponentName string `json:"component_name"`
	Platform      string `json:"platform"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type AddMenuRequest struct {
	Name          string `json:"name" binding:"required"`
	ParentId      int    `json:"parent_id"`
	Path          string `json:"path" binding:"required"`
	WebIcon       string `json:"web_icon"`
	Sort          int    `json:"sort"`
	Level         int    `json:"level"`
	ComponentName string `json:"component_name" binding:"required"`
	Platform      string `json:"platform"`
}

type EditMenuRequest struct {
	Id int `json:"id" binding:"required"`
	AddMenuRequest
}

type GetLogListReply struct {
	Id        int    `json:"id"`
	IP        string `json:"ip"`
	Status    int    `json:"status"`
	Action    string `json:"action"`
	Method    string `json:"method"`
	Cost      int64  `json:"cost"`
	Browser   string `json:"browser"`
	VisitedAt string `json:"visited_at"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type GetLogListRequest struct {
	*QueryRequest
	Status    int    `form:"status"`
	Action    string `form:"action"`
	StartTime string `form:"start_time"`
	EndTime   string `form:"end_time"`
}
