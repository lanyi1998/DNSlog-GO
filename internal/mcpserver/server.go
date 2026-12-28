package mcpserver

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/lanyi1998/DNSlog-GO/internal/middleware"
	"github.com/lanyi1998/DNSlog-GO/internal/model"
	"github.com/lanyi1998/DNSlog-GO/internal/service"
	"github.com/lanyi1998/DNSlog-GO/internal/subdomain"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	defaultRecordLimit = 100
	maxRecordLimit     = 500
	maxRequestDumpLen  = 2048
	defaultWaitTimeout = 10
	maxWaitTimeout     = 60
)

// NewHandler 返回可挂载到 HTTP 服务器(MCP Streamable HTTP)的 handler
func NewHandler() http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "dnslog-go", Version: "1.0.0"}, nil)
	registerTools(server)
	const sessionTimeout = 30 * time.Minute
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{SessionTimeout: sessionTimeout})
	secured := auth.RequireBearerToken(func(_ context.Context, t string, req *http.Request) (*auth.TokenInfo, error) {
		if t != middleware.RequestToken(req.Header) || service.ValidateToken(t) != nil {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{
			UserID:     fmt.Sprintf("%x", sha256.Sum256([]byte(t))),
			Expiration: time.Now().Add(sessionTimeout),
		}, nil
	}, nil)(handler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t := r.Header.Get("token"); t != "" {
			r.Header.Set("Authorization", "Bearer "+t)
		}
		secured.ServeHTTP(w, r)
	})
}

func token(request *mcp.CallToolRequest) (string, error) {
	if request == nil || request.Extra == nil {
		return "", service.ErrInvalidToken
	}
	t := middleware.RequestToken(request.Extra.Header)
	return t, service.ValidateToken(t)
}

type record struct {
	Type       string `json:"type"`
	Subdomain  string `json:"subdomain"`
	Ipaddress  string `json:"ipaddress"`
	IpLocation string `json:"ip_location,omitempty"`
	Request    string `json:"request,omitempty"`
	Time       int64  `json:"time"`
}

func toRecord(v model.DnsInfo) record {
	req := v.Request
	if len(req) > maxRequestDumpLen {
		req = req[:maxRequestDumpLen] + "...(truncated)"
	}
	return record{
		Type:       string(v.Type),
		Subdomain:  v.Subdomain,
		Ipaddress:  v.Ipaddress,
		IpLocation: v.IpLocation,
		Request:    req,
		Time:       v.Time,
	}
}

func parseType(s string) (model.DnsType, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "":
		return "", nil
	case "DNS":
		return model.DNS, nil
	case "HTTP":
		return model.Http, nil
	case "LDAP":
		return model.LDAP, nil
	case "RMI":
		return model.RMI, nil
	}
	return "", fmt.Errorf("unsupported type %q, expected DNS/HTTP/LDAP/RMI", s)
}

func filterRecords(data []model.DnsInfo, typ model.DnsType, limit int) (total int, records []record) {
	if limit <= 0 {
		limit = defaultRecordLimit
	}
	if limit > maxRecordLimit {
		limit = maxRecordLimit
	}
	records = []record{}
	for _, v := range data {
		if typ != "" && v.Type != typ {
			continue
		}
		total++
		if len(records) < limit {
			records = append(records, toRecord(v))
		}
	}
	return total, records
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

type emptyInput struct{}

// --- 工具输入/输出 ---

type randomSubdomainInput struct {
	Length *int `json:"length,omitempty" jsonschema:"random subdomain prefix length (1-63), default 8"`
}

type randomSubdomainOutput struct {
	Subdomain string `json:"subdomain"`
	HTTPPath  string `json:"http_path"`
}

type verifyTokenOutput struct {
	Subdomain string `json:"subdomain"`
}

type listInput struct {
	Type  string `json:"type,omitempty" jsonschema:"filter by record type: DNS/HTTP/LDAP/RMI"`
	Limit int    `json:"limit,omitempty" jsonschema:"max records to return, default 100, max 500"`
}

type listOutput struct {
	Total   int      `json:"total"`
	Records []record `json:"records"`
}

type verifyInput struct {
	Query string `json:"query" jsonschema:"full subdomain or http path to verify"`
	Type  string `json:"type,omitempty" jsonschema:"filter by record type: DNS/HTTP/LDAP/RMI"`
}

type verifyOutput struct {
	Found  bool    `json:"found"`
	Record *record `json:"record,omitempty"`
}

type bulkVerifyInput struct {
	Queries []string `json:"queries" jsonschema:"list of full subdomains or http paths to verify"`
	Type    string   `json:"type,omitempty" jsonschema:"filter by record type: DNS/HTTP/LDAP/RMI"`
}

type bulkVerifyOutput struct {
	Found []string `json:"found"`
}

type setARecordInput struct {
	Domain string `json:"domain" jsonschema:"domain suffix relative to the configured DNS domain"`
	IP     string `json:"ip" jsonschema:"IPv4 address"`
}

type setTXTRecordInput struct {
	Domain string `json:"domain" jsonschema:"domain suffix relative to the configured DNS domain"`
	TXT    string `json:"txt" jsonschema:"TXT record value"`
}

type queryIPInput struct {
	IP string `json:"ip" jsonschema:"IPv4 address to query"`
}

type queryIPOutput struct {
	Location string `json:"location"`
}

type successOutput struct {
	Success bool `json:"success"`
}

type waitInput struct {
	Query          string `json:"query" jsonschema:"full subdomain or http path to wait for"`
	Type           string `json:"type,omitempty" jsonschema:"filter by record type: DNS/HTTP/LDAP/RMI"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty" jsonschema:"timeout in seconds, default 10, max 60"`
	IntervalMS     int    `json:"interval_ms,omitempty" jsonschema:"poll interval in milliseconds, minimum 100, default 500"`
}

func pollInterval(ms int) time.Duration {
	if ms <= 0 {
		return 500 * time.Millisecond
	}
	// 超过最长等待时间的轮询无需触发，避免转换为纳秒时溢出。
	return time.Duration(min(max(ms, 100), (maxWaitTimeout+1)*1000)) * time.Millisecond
}

type waitOutput struct {
	Found    bool    `json:"found"`
	TimedOut bool    `json:"timed_out"`
	Record   *record `json:"record,omitempty"`
}

func registerTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "verify_token",
		Description: "Validate the configured token and return the user's dedicated subdomain.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, verifyTokenOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, verifyTokenOutput{}, err
		}
		return nil, verifyTokenOutput{Subdomain: service.Subdomain(t)}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "random_subdomain",
		Description: "Generate a random subdomain (and matching HTTP path) under the user's dedicated subdomain for testing.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in randomSubdomainInput) (*mcp.CallToolResult, randomSubdomainOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, randomSubdomainOutput{}, err
		}
		length := subdomain.DefaultLength
		if in.Length != nil {
			length = *in.Length
			if err := subdomain.ValidateLength(length); err != nil {
				return nil, randomSubdomainOutput{}, err
			}
		}
		prefix := service.Subdomain(t)
		label := strings.Split(prefix, ".")[0]
		r := randomString(length)
		return nil, randomSubdomainOutput{
			Subdomain: r + "." + prefix,
			HTTPPath:  "/" + label + "/" + r,
		}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_dns_data",
		Description: "Get DNS/HTTP/LDAP/RMI interaction records for the token. HTTP request dumps are truncated per record.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, listOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, listOutput{}, err
		}
		typ, err := parseType(in.Type)
		if err != nil {
			return nil, listOutput{}, err
		}
		total, records := filterRecords(service.GetDnsData(t), typ, in.Limit)
		return nil, listOutput{Total: total, Records: records}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_dns_data_clear",
		Description: "Atomically get and clear all interaction records for the token.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, listOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, listOutput{}, err
		}
		typ, err := parseType(in.Type)
		if err != nil {
			return nil, listOutput{}, err
		}
		total, records := filterRecords(service.GetDnsDataAndClean(t), typ, in.Limit)
		return nil, listOutput{Total: total, Records: records}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "clean",
		Description: "Clear all interaction records for the token.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, successOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, successOutput{}, err
		}
		service.Clean(t)
		return nil, successOutput{Success: true}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "verify_dns",
		Description: "Check whether a subdomain has an interaction record.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in verifyInput) (*mcp.CallToolResult, verifyOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, verifyOutput{}, err
		}
		typ, err := parseType(in.Type)
		if err != nil {
			return nil, verifyOutput{}, err
		}
		v := service.FindRecord(t, in.Query, typ)
		if v == nil {
			return nil, verifyOutput{Found: false}, nil
		}
		r := toRecord(*v)
		return nil, verifyOutput{Found: true, Record: &r}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "verify_http",
		Description: "Check whether an HTTP path (e.g. /subdomainPrefix/xxxx) has been visited.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in verifyInput) (*mcp.CallToolResult, verifyOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, verifyOutput{}, err
		}
		v := service.VerifyHttp(t, in.Query)
		if v == nil {
			return nil, verifyOutput{Found: false}, nil
		}
		r := toRecord(*v)
		return nil, verifyOutput{Found: true, Record: &r}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "bulk_verify_dns",
		Description: "Check which subdomains in the list have interaction records.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in bulkVerifyInput) (*mcp.CallToolResult, bulkVerifyOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, bulkVerifyOutput{}, err
		}
		typ, err := parseType(in.Type)
		if err != nil {
			return nil, bulkVerifyOutput{}, err
		}
		return nil, bulkVerifyOutput{Found: service.BulkVerify(t, in.Queries, typ)}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "bulk_verify_http",
		Description: "Check which HTTP paths in the list have been visited.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in bulkVerifyInput) (*mcp.CallToolResult, bulkVerifyOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, bulkVerifyOutput{}, err
		}
		return nil, bulkVerifyOutput{Found: service.BulkVerifyHttp(t, in.Queries)}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wait_for_record",
		Description: "Poll until a subdomain or HTTP path receives an interaction, or the timeout expires. Useful for blind/SSRF verification.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in waitInput) (*mcp.CallToolResult, waitOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, waitOutput{}, err
		}
		typ, err := parseType(in.Type)
		if err != nil {
			return nil, waitOutput{}, err
		}
		timeout := in.TimeoutSeconds
		if timeout <= 0 {
			timeout = defaultWaitTimeout
		}
		if timeout > maxWaitTimeout {
			timeout = maxWaitTimeout
		}
		timer := time.NewTimer(time.Duration(timeout) * time.Second)
		defer timer.Stop()
		ticker := time.NewTicker(pollInterval(in.IntervalMS))
		defer ticker.Stop()
		for {
			if v := service.FindRecord(t, in.Query, typ); v != nil {
				r := toRecord(*v)
				return nil, waitOutput{Found: true, Record: &r}, nil
			}
			select {
			case <-ctx.Done():
				return nil, waitOutput{}, ctx.Err()
			case <-timer.C:
				return nil, waitOutput{Found: false, TimedOut: true}, nil
			case <-ticker.C:
			}
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "set_a_record",
		Description: "Set a custom A record under the configured DNS domain. Note: DNS records are global (not isolated per token).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in setARecordInput) (*mcp.CallToolResult, successOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, successOutput{}, err
		}
		if err := service.SetARecord(t, in.Domain, in.IP); err != nil {
			return nil, successOutput{}, err
		}
		return nil, successOutput{Success: true}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "set_txt_record",
		Description: "Set a custom TXT record under the configured DNS domain. Note: DNS records are global (not isolated per token).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in setTXTRecordInput) (*mcp.CallToolResult, successOutput, error) {
		t, err := token(req)
		if err != nil {
			return nil, successOutput{}, err
		}
		if err := service.SetTXTRecord(t, in.Domain, in.TXT); err != nil {
			return nil, successOutput{}, err
		}
		return nil, successOutput{Success: true}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_ip",
		Description: "Query geolocation/ISP information for an IPv4 address.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in queryIPInput) (*mcp.CallToolResult, queryIPOutput, error) {
		if _, err := token(req); err != nil {
			return nil, queryIPOutput{}, err
		}
		location, err := service.QueryIP(in.IP)
		if err != nil {
			return nil, queryIPOutput{}, err
		}
		return nil, queryIPOutput{Location: location}, nil
	})
}
