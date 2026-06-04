package natsx

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"architecture-pro-warmhouse/apps/telemetry/internal/model"
	"architecture-pro-warmhouse/apps/telemetry/internal/trace"
)

const (
	SubjectTriggerUpdated  = "devices.trigger.updated"
	SubjectTriggerOccurred = "telemetry.trigger.occurred"
)

type Bus struct {
	conn net.Conn
	r    *bufio.Reader
	mu   sync.Mutex
}

type NATSMessagePublisher struct {
	bus *Bus
}

func Connect(url string) (*Bus, error) {
	addr := strings.TrimPrefix(url, "nats://")
	if addr == "" {
		addr = "localhost:4222"
	}
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	b := &Bus{conn: conn, r: bufio.NewReader(conn)}
	if err := b.writeLine(`CONNECT {"verbose":false,"pedantic":false,"headers":true}`); err != nil {
		conn.Close()
		return nil, err
	}
	return b, nil
}

func (b *Bus) Close() {
	if b != nil && b.conn != nil {
		_ = b.conn.Close()
	}
}

func NewNATSMessagePublisher(bus *Bus) *NATSMessagePublisher {
	return &NATSMessagePublisher{bus: bus}
}

func (p *NATSMessagePublisher) Publish(ctx context.Context, event model.TriggerOccurred) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.bus.publish(ctx, SubjectTriggerOccurred, data)
}

func (b *Bus) SubscribeTriggerUpdated(ctx context.Context, logger *slog.Logger, handle func(context.Context, model.TriggerUpdated) error) error {
	if err := b.writeLine("SUB " + SubjectTriggerUpdated + " 1"); err != nil {
		return err
	}
	go b.readLoop(ctx, logger, func(headers map[string]string, payload []byte) {
		traceID := headers[trace.Header]
		if traceID == "" {
			traceID = trace.NewID()
		}
		msgCtx := trace.WithID(ctx, traceID)
		var event model.TriggerUpdated
		if err := json.Unmarshal(payload, &event); err != nil {
			logger.ErrorContext(msgCtx, "decode trigger updated", "trace_id", traceID, "error", err)
			return
		}
		if err := handle(msgCtx, event); err != nil {
			logger.ErrorContext(msgCtx, "handle trigger updated", "trace_id", traceID, "trigger_id", event.Trigger.TriggerID, "error", err)
			return
		}
		logger.InfoContext(msgCtx, "trigger updated handled", "trace_id", traceID, "trigger_id", event.Trigger.TriggerID)
	})
	return nil
}

func (b *Bus) publish(ctx context.Context, subject string, payload []byte) error {
	headers := fmt.Sprintf("NATS/1.0\r\n%s: %s\r\n\r\n", trace.Header, trace.FromContext(ctx))
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, err := fmt.Fprintf(b.conn, "HPUB %s %d %d\r\n%s%s\r\n", subject, len(headers), len(headers)+len(payload), headers, payload); err != nil {
		return err
	}
	return nil
}

func (b *Bus) writeLine(line string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, err := fmt.Fprintf(b.conn, "%s\r\n", line)
	return err
}

func (b *Bus) readLoop(ctx context.Context, logger *slog.Logger, handle func(map[string]string, []byte)) {
	for {
		line, err := b.r.ReadString('\n')
		if err != nil {
			if ctx.Err() == nil && err != io.EOF {
				logger.ErrorContext(ctx, "nats read failed", "error", err)
			}
			return
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "INFO") || line == "+OK" {
			continue
		}
		if line == "PING" {
			_ = b.writeLine("PONG")
			continue
		}
		if !strings.HasPrefix(line, "HMSG ") {
			continue
		}
		headers, payload, err := b.readHMSG(line)
		if err != nil {
			logger.ErrorContext(ctx, "nats hmsg read failed", "error", err)
			return
		}
		handle(headers, payload)
	}
}

func (b *Bus) readHMSG(line string) (map[string]string, []byte, error) {
	parts := strings.Fields(line)
	if len(parts) < 5 {
		return nil, nil, fmt.Errorf("invalid hmsg line %q", line)
	}
	headerLen, err := strconv.Atoi(parts[len(parts)-2])
	if err != nil {
		return nil, nil, err
	}
	totalLen, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return nil, nil, err
	}
	data := make([]byte, totalLen+2)
	if _, err := io.ReadFull(b.r, data); err != nil {
		return nil, nil, err
	}
	headerBlock := string(data[:headerLen])
	payload := data[headerLen:totalLen]
	headers := map[string]string{}
	for _, line := range strings.Split(headerBlock, "\r\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok {
			headers[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return headers, payload, nil
}
