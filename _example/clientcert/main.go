package main

import (
	"fmt"
	"os"
	"path/filepath"

	gmpkcs12 "github.com/tjfoc/gmsm/pkcs12"
	gmx509 "github.com/tjfoc/gmsm/x509"

	"github.com/mzky/utils/tls"
)

var (
	rootCertFile = "root.crt"
	rootKeyFile  = "root.key"

	clientCertFile = "client.crt"
	clientKeyFile  = "client.key"
	clientPfxFile  = "client.pfx"
	pfxPassword    = "123456"
)

func main() {
	rootCertBytes, err := os.ReadFile(rootCertFile)
	if err != nil {
		panic(fmt.Errorf("读取根证书失败: %v", err))
	}
	rootKeyBytes, err := os.ReadFile(rootKeyFile)
	if err != nil {
		panic(fmt.Errorf("读取根私钥失败: %v", err))
	}

	rootCert, err := tls.ReadGmRootCert(rootCertBytes)
	if err != nil {
		panic(fmt.Errorf("解析根证书失败: %v", err))
	}
	rootKey, err := tls.ReadGmPrivKey(rootKeyBytes)
	if err != nil {
		panic(fmt.Errorf("解析根私钥失败: %v", err))
	}

	ca := &tls.GmCACert{Cert: rootCert, Key: rootKey}

	if err := ca.GenerateGmClientCert(clientKeyFile, clientCertFile); err != nil {
		panic(fmt.Errorf("生成客户端证书失败: %v", err))
	}
	fmt.Println("客户端证书生成成功:", clientCertFile, clientKeyFile)

	clientCertBytes, err := os.ReadFile(clientCertFile)
	if err != nil {
		panic(err)
	}
	clientKeyBytes, err := os.ReadFile(clientKeyFile)
	if err != nil {
		panic(err)
	}
	ccert, err := gmx509.ReadCertificateFromPem(clientCertBytes)
	if err != nil {
		panic(err)
	}
	ckey, err := gmx509.ReadPrivateKeyFromPem(clientKeyBytes, nil)
	if err != nil {
		panic(err)
	}

	pfxPath := filepath.Join(".", clientPfxFile)
	if err := gmpkcs12.SM2P12Encrypt(ccert, pfxPassword, ckey, pfxPath); err != nil {
		panic(fmt.Errorf("导出 PFX 失败: %v", err))
	}
	fmt.Println("PFX(含私钥)导出成功:", pfxPath, "密码:", pfxPassword)

	if info, err := tls.GmCertificateInfo(clientCertFile); err == nil {
		fmt.Println("证书 Subject:", info.Subject)
		fmt.Println("证书 Issuer :", info.Issuer)
		fmt.Println("有效期至   :", info.NotAfter.Local().Format("2006-01-02 15:04"))
	}
}
