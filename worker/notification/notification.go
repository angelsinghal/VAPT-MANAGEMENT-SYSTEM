package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"time"

	"github.com/angel/vapt-management-system/pkg/mailer"
	"github.com/redis/go-redis/v9"
)

type NotificationType string

const (
	EventUserCreated        NotificationType = "USER_CREATED"
	EventTaskAssigned       NotificationType = "TASK_ASSIGNED"
	EventSubmittedForReview NotificationType = "SUBMITTED_FOR_REVIEW"
	EventChangesRequested   NotificationType = "CHANGES_REQUESTED"
	EventReviewCompleted    NotificationType = "REVIEW_COMPLETED"
	EventPasswordReset      NotificationType = "PASSWORD_RESET"

	QueueName            = "email_queue"
	DeadLetterQueueName  = "dead_letter_email_queue"
	MaxRetries           = 3
)

type QueueMessage struct {
	EventType  NotificationType `json:"event_type"`
	Payload    json.RawMessage  `json:"payload"`
	RetryCount int              `json:"retry_count"`
}

// UserCreatedPayload format
type UserCreatedPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	LoginURL string `json:"login_url"`
}

// TaskAssignedPayload format
type TaskAssignedPayload struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Priority     string `json:"priority"`
	DueDate      string `json:"due_date"`
	AuditorName  string `json:"auditor_name"`
	AuditorEmail string `json:"auditor_email"`
	ReviewerName string `json:"reviewer_name"`
	ReviewerEmail string `json:"reviewer_email"`
}

// ReviewRequestPayload format
type ReviewRequestPayload struct {
	TaskID        uint   `json:"task_id"`
	TaskTitle     string `json:"task_title"`
	ReviewerName  string `json:"reviewer_name"`
	ReviewerEmail string `json:"reviewer_email"`
	SubmittedBy   string `json:"submitted_by"`
}

// RequestChangesPayload format
type RequestChangesPayload struct {
	TaskID       uint   `json:"task_id"`
	TaskTitle    string `json:"task_title"`
	AuditorName  string `json:"auditor_name"`
	AuditorEmail string `json:"auditor_email"`
	Comments     string `json:"comments"`
}

// ReviewCompletedPayload format
type ReviewCompletedPayload struct {
	TaskID       uint   `json:"task_id"`
	TaskTitle    string `json:"task_title"`
	AuditorName  string `json:"auditor_name"`
	AuditorEmail string `json:"auditor_email"`
	Status       string `json:"status"`
}

// PasswordResetPayload format
type PasswordResetPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	LoginURL string `json:"login_url"`
}

// Publish enqueues a message to Redis queue
func Publish(ctx context.Context, rdb *redis.Client, eventType NotificationType, payload any) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	msg := QueueMessage{
		EventType:  eventType,
		Payload:    payloadBytes,
		RetryCount: 0,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	return rdb.RPush(ctx, QueueName, data).Err()
}

// StartEmailWorker starts background consumer loop
func StartEmailWorker(ctx context.Context, rdb *redis.Client, mailerClient *mailer.Client) {
	log.Println("Starting async Email Worker...")
	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping email worker...")
			return
		default:
			// Block and pop from queue
			results, err := rdb.BLPop(ctx, 5*time.Second, QueueName).Result()
			if err != nil {
				if err == redis.Nil {
					continue
				}
				log.Printf("Redis queue pop error: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			if len(results) < 2 {
				continue
			}

			msgJSON := results[1]
			var msg QueueMessage
			if err := json.Unmarshal([]byte(msgJSON), &msg); err != nil {
				log.Printf("Failed to unmarshal queue message: %v. Raw: %s", err, msgJSON)
				continue
			}

			log.Printf("Processing email job: EventType=%s, Retry=%d", msg.EventType, msg.RetryCount)
			if err := HandleMessage(msg, mailerClient); err != nil {
				log.Printf("Error processing email: %v", err)
				
				// Retry mechanisms
				msg.RetryCount++
				if msg.RetryCount >= MaxRetries {
					log.Printf("Message failed after %d retries. Moving to DLQ: %s", MaxRetries, DeadLetterQueueName)
					failedData, _ := json.Marshal(msg)
					_ = rdb.RPush(ctx, DeadLetterQueueName, failedData).Err()
				} else {
					log.Printf("Re-enqueueing message for retry...")
					retryData, _ := json.Marshal(msg)
					_ = rdb.RPush(ctx, QueueName, retryData).Err()
					time.Sleep(1 * time.Second) // Small backoff
				}
			}
		}
	}
}

// HandleMessage renders template and sends email
func HandleMessage(msg QueueMessage, mailerClient *mailer.Client) error {
	var recipient, subject, body string
	var err error

	switch msg.EventType {
	case EventUserCreated:
		var p UserCreatedPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		recipient = p.Email
		subject = "Your VAPT System Account Credentials"
		body, err = renderInlineTemplate(userCreatedTemplate, p)

	case EventTaskAssigned:
		var p TaskAssignedPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		// Send to Auditor
		recipient = p.AuditorEmail
		subject = fmt.Sprintf("New Task Assigned: %s", p.Title)
		body, err = renderInlineTemplate(taskAssignedTemplate, p)

	case EventSubmittedForReview:
		var p ReviewRequestPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		recipient = p.ReviewerEmail
		subject = fmt.Sprintf("Task Submitted for Review (ID: %d): %s", p.TaskID, p.TaskTitle)
		body, err = renderInlineTemplate(reviewRequestTemplate, p)

	case EventChangesRequested:
		var p RequestChangesPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		recipient = p.AuditorEmail
		subject = fmt.Sprintf("Changes Requested on Task %d: %s", p.TaskID, p.TaskTitle)
		body, err = renderInlineTemplate(requestChangesTemplate, p)

	case EventReviewCompleted:
		var p ReviewCompletedPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		recipient = p.AuditorEmail
		subject = fmt.Sprintf("Review Completed on Task %d: %s", p.TaskID, p.TaskTitle)
		body, err = renderInlineTemplate(reviewCompletedTemplate, p)

	case EventPasswordReset:
		var p PasswordResetPayload
		if err = json.Unmarshal(msg.Payload, &p); err != nil {
			return err
		}
		recipient = p.Email
		subject = "Your Password Has Been Reset"
		body, err = renderInlineTemplate(passwordResetTemplate, p)

	default:
		return fmt.Errorf("unknown event type: %s", msg.EventType)
	}

	if err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	return mailerClient.Send(recipient, subject, body)
}

func renderInlineTemplate(tmplStr string, data any) (string, error) {
	tmpl, err := template.New("email").Parse(tmplStr)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Inline HTML templates
const userCreatedTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>Welcome to the VAPT Management System, {{.Name}}!</h2>
    <p>Your account has been created by the Administrator.</p>
    <p><strong>Login Details:</strong><br>
       Email: {{.Email}}<br>
       Temporary Password: <strong>{{.Password}}</strong>
    </p>
    <p><a href="{{.LoginURL}}" style="display: inline-block; padding: 10px 20px; background-color: #007bff; color: #fff; text-decoration: none; border-radius: 4px;">Log In Now</a></p>
    <p style="color: #ff0000;">Important: You will be required to change your password immediately after logging in.</p>
</body>
</html>
`

const taskAssignedTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>New VAPT Task Assigned</h2>
    <p>Hello <strong>{{.AuditorName}}</strong>,</p>
    <p>You have been assigned as the <strong>Auditor</strong> for the following assessment task:</p>
    <table border="1" cellpadding="8" style="border-collapse: collapse; border-color: #ddd;">
        <tr><td><strong>Title</strong></td><td>{{.Title}}</td></tr>
        <tr><td><strong>Description</strong></td><td>{{.Description}}</td></tr>
        <tr><td><strong>Priority</strong></td><td>{{.Priority}}</td></tr>
        <tr><td><strong>Due Date</strong></td><td>{{.DueDate}}</td></tr>
        <tr><td><strong>Reviewer</strong></td><td>{{.ReviewerName}}</td></tr>
    </table>
    <p>Please log in to your dashboard to view the checklist and begin the assessment.</p>
</body>
</html>
`

const reviewRequestTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>Review Requested</h2>
    <p>Hello <strong>{{.ReviewerName}}</strong>,</p>
    <p>The auditor <strong>{{.SubmittedBy}}</strong> has completed the assessment and submitted the audit report for <strong>Task #{{.TaskID}} ({{.TaskTitle}})</strong> for your review.</p>
    <p>Please log in to the system, view the checklist proofs, and verify the report findings.</p>
</body>
</html>
`

const requestChangesTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>Changes Requested on Task</h2>
    <p>Hello <strong>{{.AuditorName}}</strong>,</p>
    <p>The reviewer has requested changes/clarifications on <strong>Task #{{.TaskID}} ({{.TaskTitle}})</strong>.</p>
    <p><strong>Reviewer Comments:</strong></p>
    <blockquote style="border-left: 4px solid #ffc107; padding-left: 15px; margin-left: 0; font-style: italic;">
        {{.Comments}}
    </blockquote>
    <p>Please update the checklist, upload any additional evidence, modify the report, and submit it for review again.</p>
</body>
</html>
`

const reviewCompletedTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>Review Process Completed</h2>
    <p>Hello <strong>{{.AuditorName}}</strong>,</p>
    <p>The review for <strong>Task #{{.TaskID}} ({{.TaskTitle}})</strong> has been completed successfully.</p>
    <p>The final status of the task is: <strong>{{.Status}}</strong>.</p>
    <p>No further actions are required. Thank you for your work!</p>
</body>
</html>
`

const passwordResetTemplate = `
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <h2>Password Reset</h2>
    <p>Hello {{.Name}},</p>
    <p>Your password has been reset by the administrator.</p>
    <p><strong>New Temp Password:</strong> <strong>{{.Password}}</strong></p>
    <p><a href="{{.LoginURL}}" style="display: inline-block; padding: 10px 20px; background-color: #28a745; color: #fff; text-decoration: none; border-radius: 4px;">Log In Now</a></p>
    <p style="color: #ff0000;">Important: You must update your password from your profile settings immediately.</p>
</body>
</html>
`