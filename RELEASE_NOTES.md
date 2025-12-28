# Release Notes Template

## go_encrypt v1.0.0

### 新增功能
- 🎯 跨平台支持：Windows x64、Linux x64、macOS ARM、Linux ARM
- 🔐 AES-256 文件加密/解密
- 📊 实时进度条显示
- 📦 版本号注入和显示

### 支持平台
- Windows x64 (amd64)
- Linux x64 (amd64)
- macOS ARM (Apple Silicon)
- Linux ARM (arm64)

### 使用方法
```bash
# 加密
./go_encrypt -encrypt -src data -dst encrypt

# 解密
./go_encrypt -decrypt -src encrypt -dst decrypt
```

### 下载
请根据您的平台选择对应的二进制文件下载。
