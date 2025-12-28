package main

import (
        "crypto/aes"
        "crypto/cipher"
        "crypto/rand"
        "flag"
        "fmt"
        "io"
        "log"
        "os"
        "path/filepath"

        "github.com/schollz/progressbar/v3"
)

const defaultKey = "your_32_byte_key_here_pass@word_" // 32字节密钥

// Version can be set at build time using -ldflags "-X main.Version=..."
var Version string = "dev"

func encryptFile(src, dst string, key []byte) error {
        srcFile, err := os.Open(src)
        if err != nil {
                return err
        }
        defer srcFile.Close()

        dstFile, err := os.Create(dst)
        if err != nil {
                return err
        }
        defer dstFile.Close()

        // 获取文件大小用于进度条
        fileInfo, _ := srcFile.Stat()
        fileSize := fileInfo.Size()

        block, err := aes.NewCipher(key)
        if err != nil {
                return err
        }

        // 生成随机IV
        iv := make([]byte, block.BlockSize())
        if _, err := rand.Read(iv); err != nil {
                return err
        }

        // 写入IV到文件头部
        if _, err := dstFile.Write(iv); err != nil {
                return err
        }

        // 创建CTR流加密器
        stream := cipher.NewCTR(block, iv)

        // 创建进度条
        bar := progressbar.NewOptions64(
                fileSize,
                progressbar.OptionSetDescription(fmt.Sprintf("加密: %s", filepath.Base(src))),
                progressbar.OptionSetWriter(os.Stderr),
                progressbar.OptionShowCount(),
                progressbar.OptionShowIts(),
                progressbar.OptionSetItsString("B"),
                progressbar.OptionOnCompletion(func() {
                        fmt.Fprintf(os.Stderr, "\n")
                }),
        )

        // 使用MultiWriter同时写入文件和进度条
        writer := &cipher.StreamWriter{S: stream, W: io.MultiWriter(dstFile, bar)}

        // 流式拷贝数据（自动加密）
        if _, err := io.Copy(writer, srcFile); err != nil {
                return err
        }

        return nil
}

func decryptFile(src, dst string, key []byte) error {
        srcFile, err := os.Open(src)
        if err != nil {
                return err
        }
        defer srcFile.Close()

        dstFile, err := os.Create(dst)
        if err != nil {
                return err
        }
        defer dstFile.Close()

        block, err := aes.NewCipher(key)
        if err != nil {
                return err
        }

        // 读取IV
        iv := make([]byte, block.BlockSize())
        if _, err := io.ReadFull(srcFile, iv); err != nil {
                return err
        }

        // 获取文件大小用于进度条（减去IV大小）
        fileInfo, _ := srcFile.Stat()
        fileSize := fileInfo.Size() - int64(block.BlockSize())

        // 创建CTR流解密器
        stream := cipher.NewCTR(block, iv)
        reader := &cipher.StreamReader{S: stream, R: srcFile}

        // 创建进度条
        bar := progressbar.NewOptions64(
                fileSize,
                progressbar.OptionSetDescription(fmt.Sprintf("解密: %s", filepath.Base(src))),
                progressbar.OptionSetWriter(os.Stderr),
                progressbar.OptionShowCount(),
                progressbar.OptionShowIts(),
                progressbar.OptionSetItsString("B"),
                progressbar.OptionOnCompletion(func() {
                        fmt.Fprintf(os.Stderr, "\n")
                }),
        )

        // 流式拷贝数据（自动解密）
        if _, err := io.Copy(io.MultiWriter(dstFile, bar), reader); err != nil {
                return err
        }

        return nil
}

func main() {
        var (
                encryptFlag bool
                decryptFlag bool
                sourceDir   string
                targetDir   string
        )

        flag.BoolVar(&encryptFlag, "encrypt", false, "加密模式")
        flag.BoolVar(&decryptFlag, "decrypt", false, "解密模式")
        flag.StringVar(&sourceDir, "src", "", "源目录路径（加密默认：data，解密默认：encrypt）")
        flag.StringVar(&targetDir, "dst", "", "目标目录路径（加密默认：encrypt，解密默认：decrypt）")
        flag.Parse()

        // 密钥验证
        key := []byte(defaultKey)
        if len(key) != 32 {
                log.Fatalf("密钥长度错误：当前长度 %d（应为32字节）", len(key))
        }

        // 根据模式设置默认路径
        switch {
        case encryptFlag:
                if sourceDir == "" {
                        sourceDir = "data"
                }
                if targetDir == "" {
                        targetDir = "encrypt"
                }
        case decryptFlag:
                if sourceDir == "" {
                        sourceDir = "encrypt"
                }
                if targetDir == "" {
                        targetDir = "decrypt"
                }
        default:
                log.Fatal("必须指定加密或解密模式（-encrypt 或 -decrypt）")
        }

        switch {
        case encryptFlag:
                log.Printf("开始加密 %s → %s", sourceDir, targetDir)

                // 先统计文件总数
                var fileCount int64
                filepath.WalkDir(sourceDir, func(path string, d os.DirEntry, err error) error {
                        if err == nil && !d.IsDir() {
                                fileCount++
                        }
                        return nil
                })

                log.Printf("共发现 %d 个文件需要加密", fileCount)

                // 创建总体进度条
                bar := progressbar.NewOptions64(
                        fileCount,
                        progressbar.OptionSetDescription("总体进度"),
                        progressbar.OptionSetWriter(os.Stdout),
                        progressbar.OptionShowCount(),
                        progressbar.OptionShowIts(),
                        progressbar.OptionSetItsString("files"),
                        progressbar.OptionSetPredictTime(true),
                )

                err := filepath.WalkDir(sourceDir, func(path string, d os.DirEntry, err error) error {
                        if err != nil {
                                return err
                        }
                        relPath, err := filepath.Rel(sourceDir, path)
                        if err != nil {
                                log.Printf("路径解析失败: %s → %v", path, err)
                                return err
                        }

                        if d.IsDir() {
                                targetPath := filepath.Join(targetDir, relPath)
                                if err := os.MkdirAll(targetPath, 0755); err != nil {
                                        log.Printf("创建目录 %s 失败: %v", targetPath, err)
                                        return err
                                }
                                return nil
                        }

                        targetFile := filepath.Join(targetDir, relPath)
                        if err := encryptFile(path, targetFile, key); err != nil {
                                log.Printf("加密文件 %s 失败: %v", path, err)
                                return err
                        }

                        // 更新总体进度
                        bar.Add(1)
                        return nil
                })
                if err != nil {
                        log.Fatal(err)
                }
                log.Printf("\n加密完成：目标目录 %s", targetDir)

        case decryptFlag:
                log.Printf("开始解密 %s → %s", sourceDir, targetDir)

                // 先统计文件总数
                var fileCount int64
                filepath.WalkDir(sourceDir, func(path string, d os.DirEntry, err error) error {
                        if err == nil && !d.IsDir() {
                                fileCount++
                        }
                        return nil
                })

                log.Printf("共发现 %d 个文件需要解密", fileCount)

                // 创建总体进度条
                bar := progressbar.NewOptions64(
                        fileCount,
                        progressbar.OptionSetDescription("总体进度"),
                        progressbar.OptionSetWriter(os.Stdout),
                        progressbar.OptionShowCount(),
                        progressbar.OptionShowIts(),
                        progressbar.OptionSetItsString("files"),
                        progressbar.OptionSetPredictTime(true),
                )

                err := filepath.WalkDir(sourceDir, func(path string, d os.DirEntry, err error) error {
                        if err != nil {
                                return err
                        }
                        relPath, err := filepath.Rel(sourceDir, path)
                        if err != nil {
                                log.Printf("路径解析失败: %s → %v", path, err)
                                return err
                        }

                        if d.IsDir() {
                                targetPath := filepath.Join(targetDir, relPath)
                                if err := os.MkdirAll(targetPath, 0755); err != nil {
                                        log.Printf("创建目录 %s 失败: %v", targetPath, err)
                                        return err
                                }
                                return nil
                        }

                        targetFile := filepath.Join(targetDir, relPath)
                        if err := decryptFile(path, targetFile, key); err != nil {
                                log.Printf("解密文件 %s 失败: %v", path, err)
                                return err
                        }

                        // 更新总体进度
                        bar.Add(1)
                        return nil
                })
                if err != nil {
                        log.Fatal(err)
                }
                log.Printf("\n解密完成：目标目录 %s", targetDir)
        }
}