package stream

import (
	"context"
	"encoding/json"
	"fmt"

	"xm-company-service/internal/domain"
	"xm-company-service/internal/service"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

const (
	TopicCompanyEvents = "company-events"
)

// Event types
const (
	TypeCreated = "CompanyCreated"
	TypeUpdated = "CompanyUpdated"
	TypeDeleted = "CompanyDeleted"
)

// CompanyEvent defines the JSON payload sent to Kafka.
type CompanyEvent struct {
	EventType string      `json:"event_type"`
	Payload   interface{} `json:"payload"`
}

type kafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string) service.EventProducer {
	return &kafkaProducer{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  TopicCompanyEvents,
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
		},
	}
}

func (p *kafkaProducer) PublishCompanyCreated(ctx context.Context, company *domain.Company) error {
	return p.publish(ctx, company.ID(), TypeCreated, p.mapToDTO(company))
}

func (p *kafkaProducer) PublishCompanyUpdated(ctx context.Context, company *domain.Company) error {
	return p.publish(ctx, company.ID(), TypeUpdated, p.mapToDTO(company))
}

func (p *kafkaProducer) PublishCompanyDeleted(ctx context.Context, id uuid.UUID) error {
	return p.publish(ctx, id, TypeDeleted, map[string]string{"id": id.String()})
}

// mapToDTO converts the domain entity to a serializable DTO.
// We can reuse the rest.CompanyResponse here.
func (p *kafkaProducer) mapToDTO(c *domain.Company) service.CompanyResponse {
	return service.CompanyResponse{
		ID:                c.ID().String(),
		Name:              c.Name(),
		Description:       c.Description(),
		AmountOfEmployees: c.AmountOfEmployees(),
		Registered:        c.Registered(),
		Type:              string(c.Type()),
	}
}

func (p *kafkaProducer) publish(ctx context.Context, key uuid.UUID, eventType string, payload interface{}) error {
	event := CompanyEvent{
		EventType: eventType,
		Payload:   payload,
	}

	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key.String()), // Ensuring order per company ID
		Value: value,
	})

	if err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	return nil
}

// Close ensures the writer connection is terminated gracefully.
func (p *kafkaProducer) Close() error {
	return p.writer.Close()
}
