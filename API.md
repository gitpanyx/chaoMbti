# Mini App 后端接口文档

> 版本: v1.0  
> 基础URL: `http://127.0.0.1:8080`  
> 内容格式: `application/json`

---

## 通用说明

### 鉴权方式

除 `/api/login` 外，其余接口需在请求头携带 JWT Token：

```
Authorization: Bearer <token>
```

### 统一响应格式

| 字段 | 类型 | 说明 |
|------|------|------|
| code | int | 0=成功, 400/404/500=错误 |
| msg | string | 提示信息 |
| data | object | 响应数据（可选） |

---

## 1. 用户登录

登录获取 Token。当前为模拟模式，无需真实微信 code。

**POST** `/api/login`

### 请求参数 (JSON Body)

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| code | string | 是 | 微信登录凭证，模拟模式可传任意非空字符串 |

### 请求示例

```json
{
  "code": "mock-wx-code-123"
}
```

### 响应示例

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "token": "mock-jwt-token"
  }
}
```

### 错误响应

| code | msg | 原因 |
|------|-----|------|
| 400 | invalid params | code 字段缺失 |

---

## 2. 获取用户信息

获取当前登录用户的基本信息。

**GET** `/api/user/info`

> 需要鉴权：`Authorization: Bearer <token>`

### 请求参数

无

### 响应示例

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "id": 1,
    "open_id": "oxxxxxxxxxxxxx",
    "nickname": "开发用户",
    "avatar": "",
    "phone": "",
    "created_at": "2026-06-03T12:00:00Z",
    "updated_at": "2026-06-03T12:00:00Z"
  }
}
```

### 响应字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| data.id | int | 用户ID |
| data.open_id | string | 微信 OpenID |
| data.nickname | string | 昵称 |
| data.avatar | string | 头像URL |
| data.phone | string | 手机号 |
| data.created_at | string | 注册时间 UTC |
| data.updated_at | string | 最后更新时间 UTC |

### 错误响应

| code | msg | 原因 |
|------|-----|------|
| 404 | user not found | 用户不存在 |

---

## 3. 更新用户信息

修改当前用户的昵称、头像、手机号。

**PUT** `/api/user/info`

> 需要鉴权：`Authorization: Bearer <token>`

### 请求参数 (JSON Body)

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| nickname | string | 否 | 昵称（1-64字符） |
| avatar | string | 否 | 头像URL |
| phone | string | 否 | 手机号 |

### 请求示例

```json
{
  "nickname": "小明",
  "avatar": "https://example.com/avatar.png",
  "phone": "13800000000"
}
```

### 响应示例

```json
{
  "code": 0,
  "msg": "ok"
}
```

### 错误响应

| code | msg | 原因 |
|------|-----|------|
| 400 | invalid params | 请求参数格式错误 |
| 500 | update failed | 数据库更新失败 |

---

## 接口总览

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | /api/login | 否 | 用户登录，获取Token |
| GET | /api/user/info | 是 | 获取当前用户信息 |
| PUT | /api/user/info | 是 | 更新用户信息 |

---

## 数据库表结构

### users

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT UNSIGNED | 主键自增 |
| open_id | VARCHAR(64) | 微信OpenID，唯一索引 |
| nickname | VARCHAR(64) | 昵称 |
| avatar | VARCHAR(512) | 头像URL |
| phone | VARCHAR(20) | 手机号 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |
| deleted_at | DATETIME | 软删除时间（GORM） |
*（内容由AI生成，仅供参考）*
