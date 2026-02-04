# 🔐 Go OAuth2 Provider

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![OAuth2](https://img.shields.io/badge/OAuth-2.0-orange?style=for-the-badge)

A complete OAuth2 authorization server with multiple grant types and PKCE support.

## ✨ Features

- 🔑 **Authorization Code** - Standard OAuth2 flow
- 🔄 **Refresh Token** - Token renewal
- 🤖 **Client Credentials** - Machine-to-machine
- 🔒 **PKCE Support** - Enhanced security
- 👤 **UserInfo Endpoint** - OpenID Connect style
- 🎨 **Beautiful UI** - Login and consent screens

## 🚀 Installation & Run

```bash
go build -o go-oauth2-provider main.go
./go-oauth2-provider
```

Demo: `http://localhost:8080`

## 📚 Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/oauth/authorize` | Authorization |
| POST | `/oauth/token` | Token exchange |
| GET | `/oauth/userinfo` | User info |
| POST | `/oauth/revoke` | Revoke token |

## 🧪 Demo Credentials

**Client:**
- client_id: `client1`
- client_secret: `secret123`

**User:**
- username: `demo`
- password: `demo123`

## 📝 Example Flow

```bash
# 1. Redirect user to authorize
/oauth/authorize?client_id=client1&redirect_uri=http://localhost:8080/callback&response_type=code&scope=read profile

# 2. Exchange code for token
curl -X POST http://localhost:8080/oauth/token \
  -d "grant_type=authorization_code&code=AUTH_CODE&client_id=client1&client_secret=secret123"

# 3. Access protected resource
curl http://localhost:8080/oauth/userinfo \
  -H "Authorization: Bearer ACCESS_TOKEN"
```

## 📄 License

MIT License
