package config

import (
	"reflect"
	"testing"
)

func TestAddConfigFunc(t *testing.T) {

	Add("test", func() map[string]any {
		return map[string]any{
			"testkey": "testvalue",
		}
	})
	t.Log(toJSON(ConfigFuncs["test"]))
}

func TestGet(t *testing.T) {
	// Get 依赖包级 viper 实例，这里直接写入测试数据（无需加载 .env）
	viper.Set("test.string", "testvalue")
	viper.Set("test.int", 42)
	viper.Set("test.int64", int64(42))
	viper.Set("test.float", 3.14)
	viper.Set("test.bool", true)
	viper.Set("test.map", map[string]string{"key": "value"})
	viper.Set("test.int_string", "42")
	viper.Set("test.bool_string", "true")
	viper.Set("test.nested.key", "nestedValue")

	tests := []struct {
		name   string
		get    func() (any, bool)
		want   any
		wantOk bool
	}{
		// 类型匹配，直接返回
		{
			name:   "string 类型匹配",
			get:    func() (any, bool) { v, ok := Get[string]("test.string"); return v, ok },
			want:   "testvalue",
			wantOk: true,
		},
		{
			name:   "int 类型匹配",
			get:    func() (any, bool) { v, ok := Get[int]("test.int"); return v, ok },
			want:   42,
			wantOk: true,
		},
		{
			name:   "int64 类型匹配",
			get:    func() (any, bool) { v, ok := Get[int64]("test.int64"); return v, ok },
			want:   int64(42),
			wantOk: true,
		},
		{
			name:   "float64 类型匹配",
			get:    func() (any, bool) { v, ok := Get[float64]("test.float"); return v, ok },
			want:   3.14,
			wantOk: true,
		},
		{
			name:   "bool 类型匹配",
			get:    func() (any, bool) { v, ok := Get[bool]("test.bool"); return v, ok },
			want:   true,
			wantOk: true,
		},
		{
			name:   "map[string]string 类型匹配",
			get:    func() (any, bool) { v, ok := Get[map[string]string]("test.map"); return v, ok },
			want:   map[string]string{"key": "value"},
			wantOk: true,
		},

		// 类型不匹配，走 cast 转换
		{
			name:   "string 转 int",
			get:    func() (any, bool) { v, ok := Get[int]("test.int_string"); return v, ok },
			want:   42,
			wantOk: true,
		},
		{
			name:   "int 转 string",
			get:    func() (any, bool) { v, ok := Get[string]("test.int"); return v, ok },
			want:   "42",
			wantOk: true,
		},
		{
			name:   "int 转 int64",
			get:    func() (any, bool) { v, ok := Get[int64]("test.int"); return v, ok },
			want:   int64(42),
			wantOk: true,
		},
		{
			name:   "int 转 float64",
			get:    func() (any, bool) { v, ok := Get[float64]("test.int"); return v, ok },
			want:   float64(42),
			wantOk: true,
		},
		{
			name:   "string 转 bool",
			get:    func() (any, bool) { v, ok := Get[bool]("test.bool_string"); return v, ok },
			want:   true,
			wantOk: true,
		},

		// 嵌套键路径
		{
			name:   "点号分隔的嵌套键",
			get:    func() (any, bool) { v, ok := Get[string]("test.nested.key"); return v, ok },
			want:   "nestedValue",
			wantOk: true,
		},

		// key 不存在，返回零值和 false
		{
			name:   "key 不存在时 string 返回零值",
			get:    func() (any, bool) { v, ok := Get[string]("test.not_exist"); return v, ok },
			want:   "",
			wantOk: false,
		},
		{
			name:   "key 不存在时 int 返回零值",
			get:    func() (any, bool) { v, ok := Get[int]("test.not_exist"); return v, ok },
			want:   0,
			wantOk: false,
		},
		{
			name:   "key 不存在时 map 返回 nil",
			get:    func() (any, bool) { v, ok := Get[map[string]string]("test.not_exist"); return v, ok },
			want:   map[string]string(nil),
			wantOk: false,
		},

		// 值存在但类型转换失败时，返回零值和 false
		{
			name:   "非法字符串转 int 失败",
			get:    func() (any, bool) { v, ok := Get[int]("test.string"); return v, ok },
			want:   0,
			wantOk: false,
		},
		{
			name:   "非法字符串转 bool 失败",
			get:    func() (any, bool) { v, ok := Get[bool]("test.string"); return v, ok },
			want:   false,
			wantOk: false,
		},
		{
			name:   "非法字符串转 float64 失败",
			get:    func() (any, bool) { v, ok := Get[float64]("test.string"); return v, ok },
			want:   float64(0),
			wantOk: false,
		},
		{
			name:   "字符串转 map[string]string 失败",
			get:    func() (any, bool) { v, ok := Get[map[string]string]("test.string"); return v, ok },
			want:   map[string]string(nil),
			wantOk: false,
		},
		{
			name:   "map 转 string 失败",
			get:    func() (any, bool) { v, ok := Get[string]("test.map"); return v, ok },
			want:   "",
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.get()
			if ok != tt.wantOk {
				t.Errorf("ok = %v, 期望 %v", ok, tt.wantOk)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("value = %#v, 期望 %#v", got, tt.want)
			}
		})
	}
}

func TestGetDefault(t *testing.T) {
	viper.Set("testkey", "testvalue")
	tests := []struct {
		name string
		fn   func() any
		want any
	}{
		{
			name: "key 存在时返回对应值",
			fn:   func() any { v := GetWithDefault[string]("testkey", "testvalue"); return v },
			want: "testvalue",
		},
		{
			name: "key 不存在时返回默认值",
			fn:   func() any { v := GetWithDefault[string]("not_exist_key", "testvalue"); return v },
			want: "testvalue",
		},
		{
			name: "类型转换失败时返回默认值",
			fn:   func() any { v := GetWithDefault[int]("testkey", 6); return v },
			want: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fn()
			if got != tt.want {
				t.Errorf("ok = %v, 期望 %v", got, tt.want)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("value = %#v, 期望 %#v", got, tt.want)
			}
		})
	}
}

func TestMustGet(t *testing.T) {
	viper.Set("mustget.string", "testvalue")
	viper.Set("mustget.int", 42)
	viper.Set("mustget.int64", int64(42))
	viper.Set("mustget.float", 3.14)
	viper.Set("mustget.bool", true)
	viper.Set("mustget.map", map[string]string{"key": "value"})
	viper.Set("mustget.int_string", "42")

	// 1. 取值成功：直接返回配置值
	t.Run("取值成功", func(t *testing.T) {
		tests := []struct {
			name string
			fn   func() any
			want any
		}{
			{
				name: "string 类型",
				fn:   func() any { return MustGet[string]("mustget.string") },
				want: "testvalue",
			},
			{
				name: "int 类型",
				fn:   func() any { return MustGet[int]("mustget.int") },
				want: 42,
			},
			{
				name: "int64 类型",
				fn:   func() any { return MustGet[int64]("mustget.int64") },
				want: int64(42),
			},
			{
				name: "float64 类型",
				fn:   func() any { return MustGet[float64]("mustget.float") },
				want: 3.14,
			},
			{
				name: "bool 类型",
				fn:   func() any { return MustGet[bool]("mustget.bool") },
				want: true,
			},
			{
				name: "map[string]string 类型",
				fn:   func() any { return MustGet[map[string]string]("mustget.map") },
				want: map[string]string{"key": "value"},
			},
			{
				name: "string 转 int",
				fn:   func() any { return MustGet[int]("mustget.int_string") },
				want: 42,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := tt.fn()
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("value = %#v, 期望 %#v", got, tt.want)
				}
			})
		}
	})

	// 2. 取值失败：panic，且消息包含配置项路径
	t.Run("取值失败时 panic", func(t *testing.T) {
		tests := []struct {
			name string
			fn   func()
			want string
		}{
			{
				name: "key 不存在（string）",
				fn:   func() { MustGet[string]("mustget.not_exist") },
				want: "配置项 [mustget.not_exist] 不存在或类型转换失败",
			},
			{
				name: "key 不存在（int）",
				fn:   func() { MustGet[int]("mustget.not_exist_int") },
				want: "配置项 [mustget.not_exist_int] 不存在或类型转换失败",
			},
			{
				name: "key 不存在（map）",
				fn:   func() { MustGet[map[string]string]("mustget.not_exist_map") },
				want: "配置项 [mustget.not_exist_map] 不存在或类型转换失败",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				defer func() {
					r := recover()
					if r == nil {
						t.Errorf("期望 panic，但没有发生")
						return
					}
					got, ok := r.(string)
					if !ok {
						t.Errorf("panic 值类型 = %T, 期望 string", r)
						return
					}
					if got != tt.want {
						t.Errorf("panic 消息 = %q, 期望 %q", got, tt.want)
					}
				}()
				tt.fn()
			})
		}
	})

	// 3. 类型转换失败同样 panic
	t.Run("类型转换失败时 panic", func(t *testing.T) {
		tests := []struct {
			name string
			fn   func()
			want string
		}{
			{
				name: "非法字符串转 int",
				fn:   func() { MustGet[int]("mustget.string") },
				want: "配置项 [mustget.string] 不存在或类型转换失败",
			},
			{
				name: "非法字符串转 bool",
				fn:   func() { MustGet[bool]("mustget.string") },
				want: "配置项 [mustget.string] 不存在或类型转换失败",
			},
			{
				name: "字符串转 map[string]string",
				fn:   func() { MustGet[map[string]string]("mustget.string") },
				want: "配置项 [mustget.string] 不存在或类型转换失败",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				defer func() {
					r := recover()
					if r == nil {
						t.Errorf("期望 panic，但没有发生")
						return
					}
					got, ok := r.(string)
					if !ok {
						t.Errorf("panic 值类型 = %T, 期望 string", r)
						return
					}
					if got != tt.want {
						t.Errorf("panic 消息 = %q, 期望 %q", got, tt.want)
					}
				}()
				tt.fn()
			})
		}
	})
}
