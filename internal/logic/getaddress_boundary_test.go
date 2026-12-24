package logic

import (
	"context"
	"sync"
	"testing"

	"github.com/itzujun/ai-codeview-example/internal/config"
	"github.com/itzujun/ai-codeview-example/internal/svc"
	"github.com/itzujun/ai-codeview-example/internal/types"
)

func TestGetAddress_Boundary(t *testing.T) {
	// 自定义 Store：id=3 的用户 Address 非 nil，但 City 为空字符串。
	emptyCitySC := &svc.ServiceContext{
		Store: &svc.Store{
			Users: map[int64]*svc.User{
				3: {Name: "Carol", Address: &svc.Address{City: ""}},
			},
		},
	}

	tests := []struct {
		name     string
		sc       *svc.ServiceContext
		req      *types.UserReq
		wantResp *types.AddressResp
		wantErr  error
	}{
		{
			name: "存在且有地址_返回姓名和城市",
			sc:   svc.NewServiceContext(config.Config{}),
			req:  &types.UserReq{Id: 1},
			wantResp: &types.AddressResp{
				Name: "Alice",
				City: "Singapore",
			},
		},
		{
			name:    "地址为nil_返回ErrAddressNotFound且响应为nil",
			sc:      svc.NewServiceContext(config.Config{}),
			req:     &types.UserReq{Id: 2},
			wantErr: svc.ErrAddressNotFound,
		},
		{
			name: "地址非nil但城市为空_返回空城市且无错误",
			sc:   emptyCitySC,
			req:  &types.UserReq{Id: 3},
			wantResp: &types.AddressResp{
				Name: "Carol",
				City: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := NewGetAddressLogic(context.Background(), tt.sc).GetAddress(tt.req)
			if err != tt.wantErr {
				t.Fatalf("GetAddress(%+v) error = %v, want %v", tt.req, err, tt.wantErr)
			}
			if tt.wantResp == nil {
				if resp != nil {
					t.Fatalf("GetAddress(%+v) resp = %+v, want nil", tt.req, resp)
				}
				return
			}
			if resp == nil {
				t.Fatalf("GetAddress(%+v) resp = nil, want %+v", tt.req, tt.wantResp)
			}
			if resp.Name != tt.wantResp.Name || resp.City != tt.wantResp.City {
				t.Errorf("GetAddress(%+v) resp = %+v, want %+v", tt.req, resp, tt.wantResp)
			}
		})
	}
}

func TestGetAddress_ConcurrentReads(t *testing.T) {
	ctx := context.Background()
	sc := svc.NewServiceContext(config.Config{})
	l := NewGetAddressLogic(ctx, sc)

	const n = 50
	resps := make([]*types.AddressResp, n)
	errs := make([]error, n)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				resps[i], errs[i] = l.GetAddress(&types.UserReq{Id: 1})
			} else {
				resps[i], errs[i] = l.GetAddress(&types.UserReq{Id: 2})
			}
		}(i)
	}
	wg.Wait()

	for i := 0; i < n; i++ {
		if i%2 == 0 {
			if errs[i] != nil {
				t.Errorf("并发调用 id=1 第 %d 次 error = %v, want nil", i, errs[i])
				continue
			}
			if resps[i] == nil || resps[i].Name != "Alice" || resps[i].City != "Singapore" {
				t.Errorf("并发调用 id=1 第 %d 次 resp = %+v, want Alice/Singapore", i, resps[i])
			}
		} else {
			if errs[i] != svc.ErrAddressNotFound {
				t.Errorf("并发调用 id=2 第 %d 次 error = %v, want ErrAddressNotFound", i, errs[i])
				continue
			}
			if resps[i] != nil {
				t.Errorf("并发调用 id=2 第 %d 次 resp = %+v, want nil", i, resps[i])
			}
		}
	}
}
