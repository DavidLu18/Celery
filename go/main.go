package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gomodule/redigo/redis"
	celery "github.com/marselester/gopher-celery"
)

type CalculationResult struct {
	Operation string                 `json:"operation"`
	Arguments map[string]interface{} `json:"arguments"`
	Result    *float64               `json:"result"`
	TaskID    string                 `json:"task_id"`
	Status    string                 `json:"status"`
	Error     *string                `json:"error,omitempty"`
}

type ArithmeticClient struct {
	app *celery.App
}

func NewArithmeticClient() (*ArithmeticClient, error) {
	pool := &redis.Pool{
		MaxIdle:     3,
		IdleTimeout: 240 * time.Second,
		Dial: func() (redis.Conn, error) {
			return redis.Dial("tcp", "localhost:6379")
		},
	}

	conn := pool.Get()
	defer conn.Close()
	if _, err := conn.Do("PING"); err != nil {
		return nil, fmt.Errorf("không thể kết nối Redis: %v", err)
	}

	app := celery.NewApp()
	return &ArithmeticClient{app: app}, nil
}

func (c *ArithmeticClient) Add(a, b float64) (*CalculationResult, error) {
	log.Printf("Gửi task ADD: %.2f + %.2f", a, b)
	return c.sendTask("arithmetic.add", a, b)
}

func (c *ArithmeticClient) Subtract(a, b float64) (*CalculationResult, error) {
	log.Printf("Gửi task SUBTRACT: %.2f - %.2f", a, b)
	return c.sendTask("arithmetic.subtract", a, b)
}

func (c *ArithmeticClient) Multiply(a, b float64) (*CalculationResult, error) {
	log.Printf("Gửi task MULTIPLY: %.2f * %.2f", a, b)
	return c.sendTask("arithmetic.multiply", a, b)
}

func (c *ArithmeticClient) Divide(a, b float64) (*CalculationResult, error) {
	log.Printf("Gửi task DIVIDE: %.2f / %.2f", a, b)
	return c.sendTask("arithmetic.divide", a, b)
}

func (c *ArithmeticClient) sendTask(taskName string, a, b float64) (*CalculationResult, error) {
	err := c.app.Delay(taskName, "celery", a, b)
	if err != nil {
		return nil, fmt.Errorf("lỗi khi gửi task %s: %v", taskName, err)
	}

	log.Printf("✓ Task %s đã được gửi thành công", taskName)

	return &CalculationResult{
		Operation: getOperationName(taskName),
		Arguments: map[string]interface{}{
			"a": a,
			"b": b,
		},
		Result: nil,    
		TaskID: "sent", 
		Status: "sent",
		Error:  nil,
	}, nil
}

func getOperationName(taskName string) string {
	switch taskName {
	case "arithmetic.add":
		return "addition"
	case "arithmetic.subtract":
		return "subtraction"
	case "arithmetic.multiply":
		return "multiplication"
	case "arithmetic.divide":
		return "division"
	default:
		return "unknown"
	}
}

func (c *ArithmeticClient) Close() error {
	return nil
}

func main() {
	fmt.Println("=== CELERY GO CLIENT DEMO ===")
	fmt.Println("Demo gọi Python Celery tasks từ Go client")
	fmt.Println()

	client, err := NewArithmeticClient()
	if err != nil {
		log.Fatalf("Lỗi khởi tạo client: %v", err)
	}
	defer client.Close()

	fmt.Println("✓ Kết nối thành công đến Redis broker")
	fmt.Println()

	testCases := []struct {
		name      string
		operation func(float64, float64) (*CalculationResult, error)
		a, b      float64
	}{
		{"Phép cộng", client.Add, 10.5, 5.3},
		{"Phép trừ", client.Subtract, 15.7, 8.2},
		{"Phép nhân", client.Multiply, 4.5, 2.0},
		{"Phép chia", client.Divide, 20.0, 4.0},
		{"Phép chia cho 0", client.Divide, 10.0, 0.0}, 
	}

	for i, tc := range testCases {
		fmt.Printf("[%d] Thực hiện %s: %.2f và %.2f\n", i+1, tc.name, tc.a, tc.b)

		start := time.Now()
		result, err := tc.operation(tc.a, tc.b)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("    Lỗi: %v\n", err)
		} else {
			fmt.Printf("   ✓ Task đã gửi: %s\n", formatResult(result))
			fmt.Printf("     Thời gian gửi: %v\n", duration)
		}
		fmt.Println()
	}

	fmt.Println("=== DEMO HOÀN THÀNH ===")
}

func formatResult(result *CalculationResult) string {
	if result.Status == "error" {
		return fmt.Sprintf("ERROR - %s", *result.Error)
	}

	a := result.Arguments["a"].(float64)
	b := result.Arguments["b"].(float64)

	var operator string
	switch result.Operation {
	case "addition":
		operator = "+"
	case "subtraction":
		operator = "-"
	case "multiplication":
		operator = "*"
	case "division":
		operator = "/"
	default:
		operator = "?"
	}

	return fmt.Sprintf("Đã gửi task: %.2f %s %.2f (Operation: %s)",
		a, operator, b, result.Operation)
}
