package model

import (
	"sync"

	"github.com/lanyi1998/DNSlog-GO/internal/config"
)

var UserDnsDataMap *DnsDataMap

type DnsDataMap struct {
	userDnsData       sync.Map
	Mu                sync.RWMutex
	TokenSubDomainMap map[string]string
	SubDomainTokenMap map[string]string
}

func NewDnsDataMap(conf config.UserConfig) *DnsDataMap {
	TokenSubDomainMap := make(map[string]string)
	SubDomainTokenMap := make(map[string]string)
	for token, subdomain := range conf {
		TokenSubDomainMap[token] = subdomain
		SubDomainTokenMap[subdomain] = token
	}
	return &DnsDataMap{
		TokenSubDomainMap: TokenSubDomainMap,
		SubDomainTokenMap: SubDomainTokenMap,
	}
}

// 已发布的切片只在末尾追加，调用方只读已有元素。
func (d *DnsDataMap) records(token string) []DnsInfo {
	value, ok := d.userDnsData.Load(token)
	if !ok {
		return []DnsInfo{}
	}
	return value.([]DnsInfo)
}

func (d *DnsDataMap) Find(token, query string, typ DnsType) *DnsInfo {
	data := d.records(token)
	for i := range data {
		if data[i].Subdomain == query && (typ == "" || data[i].Type == typ) {
			record := data[i]
			return &record
		}
	}
	return nil
}

func (d *DnsDataMap) Get(token string) []DnsInfo {
	data := d.records(token)
	result := make([]DnsInfo, len(data))
	copy(result, data)
	return result
}

func (d *DnsDataMap) Set(token string, data DnsInfo) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	value, ok := d.userDnsData.Load(token)
	if ok {
		d.userDnsData.Store(token, append(value.([]DnsInfo), data))
	} else {
		d.userDnsData.Store(token, []DnsInfo{data})
	}

}

func (d *DnsDataMap) Clear(token string) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	d.userDnsData.Delete(token)
}

// GetAndClear atomically removes and returns the token's current records.
func (d *DnsDataMap) GetAndClear(token string) []DnsInfo {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	data := d.Get(token)
	d.userDnsData.Delete(token)
	return data
}
