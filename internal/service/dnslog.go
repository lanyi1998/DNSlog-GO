package service

import (
	"errors"

	"github.com/lanyi1998/DNSlog-GO/internal/config"
	"github.com/lanyi1998/DNSlog-GO/internal/dns"
	"github.com/lanyi1998/DNSlog-GO/internal/ipwry"
	"github.com/lanyi1998/DNSlog-GO/internal/model"
)

var ErrInvalidToken = errors.New("Invalid token")

// ValidateToken 校验 token 是否存在于配置中
func ValidateToken(token string) error {
	if token == "" {
		return ErrInvalidToken
	}
	if _, ok := config.Config.User[token]; !ok {
		return ErrInvalidToken
	}
	return nil
}

// Subdomain 返回 token 对应的完整子域名
func Subdomain(token string) string {
	return config.Config.User[token] + "." + config.Config.Dns.Domain
}

func GetDnsData(token string) []model.DnsInfo {
	return model.UserDnsDataMap.Get(token)
}

func GetDnsDataAndClean(token string) []model.DnsInfo {
	return model.UserDnsDataMap.GetAndClear(token)
}

func Clean(token string) {
	model.UserDnsDataMap.Clear(token)
}

// FindRecord 查找命中记录, typ 为空表示不限制类型
func FindRecord(token, query string, typ model.DnsType) *model.DnsInfo {
	for _, v := range model.UserDnsDataMap.Get(token) {
		if v.Subdomain == query && (typ == "" || v.Type == typ) {
			record := v
			return &record
		}
	}
	return nil
}

func VerifyDns(token, query string) *model.DnsInfo {
	return FindRecord(token, query, "")
}

func VerifyHttp(token, query string) *model.DnsInfo {
	return FindRecord(token, query, model.Http)
}

// BulkVerify 返回 queries 中命中的项, typ 为空表示不限制类型
func BulkVerify(token string, queries []string, typ model.DnsType) []string {
	data := model.UserDnsDataMap.Get(token)
	found := make(map[string]struct{}, len(queries))
	var result []string
	for _, query := range queries {
		for _, v := range data {
			if v.Subdomain == query && (typ == "" || v.Type == typ) {
				if _, ok := found[query]; !ok {
					found[query] = struct{}{}
					result = append(result, query)
				}
				break
			}
		}
	}
	return result
}

func BulkVerifyDns(token string, subdomains []string) []string {
	return BulkVerify(token, subdomains, "")
}

func BulkVerifyHttp(token string, queries []string) []string {
	return BulkVerify(token, queries, model.Http)
}

func SetARecord(token, domain, ip string) error {
	return dns.SetARecord(token, domain, ip)
}

func SetTXTRecord(token, domain, txt string) error {
	if domain == "" || txt == "" {
		return errors.New("Domain and TXT must not be empty")
	}
	dns.SetTXTRecord(token, domain, txt)
	return nil
}

func QueryIP(ip string) (string, error) {
	return ipwry.Query(ip)
}
