package pitfalls

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func Test01NilInterface(t *testing.T) {
	// 坑：接口值由类型和值两部分组成，(*MyError)(nil) 放入接口后类型部分非 nil
	var p *MyError
	var err error = p
	if err == nil {
		t.Fatal("期望 err != nil")
	}
	// 修复：返回 nil 而不是具体类型的 nil 指针
	var okErr error
	if okErr != nil {
		t.Fatal("unreachable")
	}
}

func Test02SliceSharedBackingArray(t *testing.T) {
	s := []int{1, 2, 3}
	sub := s[1:]
	sub[0] = 99
	if s[1] != 99 {
		t.Fatal("子切片应影响原数组")
	}
	// 修复：slices.Clone 得到独立副本
	orig := []int{1, 2, 3}
	cloned := slices.Clone(orig[1:])
	cloned[0] = 99
	if orig[1] != 2 {
		t.Fatal("克隆后不应影响原数组")
	}
}

func Test03AppendResult(t *testing.T) {
	s := make([]int, 1, 1)
	_ = append(s, 2) // 坑：未赋回，s 长度仍为 1
	if len(s) != 1 {
		t.Fatal("unreachable")
	}
	// 修复：必须赋回原变量
	s = append(s, 2)
	if len(s) != 2 {
		t.Fatal("修复后长度应为 2")
	}
}

func Test04ConcurrentMapWrite(t *testing.T) {
	// 坑：并发写 map 会触发致命错误，recover 也拦不住，因此这里只演示修复版。
	m := make(map[int]int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			m[i] = i
		})
	}
	wg.Wait()
	if len(m) != 100 {
		t.Fatal("加锁后应写入 100 条")
	}
}

func Test05DeferInLoop(t *testing.T) {
	// 坑：defer 在循环里会堆积到函数返回才执行
	var closed int
	for i := range 3 {
		func() {
			defer func() { closed++ }()
			_ = i
		}() // 修复：把循环体抽成函数，defer 在每次迭代结束时执行
	}
	if closed != 3 {
		t.Fatal("期望 3 次清理")
	}
}

func Test06GoroutineLeak(t *testing.T) {
	// 坑：无退出条件的 goroutine 会永久泄漏；修复：用 ctx 或 channel 通知退出
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
			}
		}
	}()
	close(done)
}

func Test07VariableShadowing(t *testing.T) {
	err := errors.New("outer")
	if err := errors.New("inner"); err == nil {
		t.Fatal("unreachable")
	}
	// 修复：外层 err 未被覆盖
	if err.Error() != "outer" {
		t.Fatal("外层 err 被意外修改")
	}
}

func Test08CopyLock(t *testing.T) {
	c := &SafeCounter{}
	c.Add()
	// 修复：含 Mutex 的结构体用指针传递，go vet 会检查值拷贝
	if c.Value() != 1 {
		t.Fatal("期望 1")
	}
}

func Test09StringLenIsBytes(t *testing.T) {
	if len("中文") != 6 {
		t.Fatal("中文 UTF-8 占 6 字节")
	}
	if n := len([]rune("中文")); n != 2 {
		t.Fatalf("字符数应为 2, 得到 %d", n)
	}
}

func Test10NumberInMapAny(t *testing.T) {
	var m map[string]any
	_ = json.Unmarshal([]byte(`{"n":1152921504606846976}`), &m)
	if _, ok := m["n"].(float64); !ok {
		t.Fatal("JSON 反序列化默认得到 float64")
	}
	// 修复：用 json.Decoder.UseNumber() 保留精度
	dec := json.NewDecoder(strings.NewReader(`{"n":1152921504606846976}`))
	dec.UseNumber()
	var out map[string]any
	_ = dec.Decode(&out)
	if _, ok := out["n"].(json.Number); !ok {
		t.Fatal("UseNumber 后应得到 json.Number")
	}
}

func Test11TimeComparison(t *testing.T) {
	a := time.Now().UTC()
	b := a.In(time.FixedZone("CST", 8*3600))
	if a == b {
		t.Fatal("== 比较的是单调时钟和位置，结果可能意外")
	}
	if !a.Equal(b) {
		t.Fatal("Equal 比较同一瞬间")
	}
}

func Test12RangeReturnsCopy(t *testing.T) {
	items := []int{1, 2, 3}
	for _, v := range items {
		v *= 10 // 坑：修改的是副本
	}
	if items[0] != 1 {
		t.Fatal("unreachable")
	}
	// 修复：用下标修改
	for i := range items {
		items[i] *= 10
	}
	if items[0] != 10 {
		t.Fatal("修复后应修改原切片")
	}
}

func Test13ClientTimeout(t *testing.T) {
	c := &http.Client{Timeout: 5 * time.Second}
	if c.Timeout != 5*time.Second {
		t.Fatal("必须设置超时")
	}
}

func Test14CloseResponseBody(t *testing.T) {
	// 修复模式：defer resp.Body.Close()，并读完以便复用连接
	_ = func(resp *http.Response) {
		defer resp.Body.Close()
	}
}

func Test15DoubleCloseChannel(t *testing.T) {
	ch := make(chan int)
	close(ch)
	defer func() {
		if recover() == nil {
			t.Fatal("重复关闭 channel 应 panic")
		}
	}()
	close(ch) // 坑：由发送方关闭，且只关一次
}

func Test16NilMapWrite(t *testing.T) {
	var m map[string]int // 坑：向 nil map 写入会 panic
	defer func() {
		if recover() == nil {
			t.Fatal("向 nil map 写入应 panic")
		}
	}()
	m["a"] = 1
}

func Test17StructWithSlice(t *testing.T) {
	a := struct{ S []int }{[]int{1}}
	b := struct{ S []int }{[]int{1}}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("DeepEqual 可用于含切片的结构体")
	}
	c := struct{ N int }{1}
	d := struct{ N int }{1}
	if c != d {
		t.Fatal("不含切片的结构体可用 ==")
	}
}

func Test18CompareErrors(t *testing.T) {
	base := errors.New("base")
	wrapped := fmt.Errorf("context: %w", base)
	if wrapped == base {
		t.Fatal("unreachable")
	}
	if !errors.Is(wrapped, base) {
		t.Fatal("修复：使用 errors.Is 匹配包装后的错误")
	}
}

func Test19PointerReceiverInterface(t *testing.T) {
	var _ Counter = (*PointerReceiver)(nil)
	// var _ Counter = PointerReceiver{} // 坑：值类型不满足接口，编译报错
}

func Test20StructTagTypo(t *testing.T) {
	type Bad struct {
		Name string `json:"naem"` // 坑：拼写错误不会报错，只会静默输出错误字段名
	}
	b, _ := json.Marshal(Bad{Name: "A"})
	var m map[string]string
	_ = json.Unmarshal(b, &m)
	if m["name"] != "" || m["naem"] != "A" {
		t.Fatal("tag 拼错导致字段名不符合预期")
	}
}
