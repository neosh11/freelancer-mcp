package user

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

func ClientCreateMessageThread(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}
	members, err := getIntSliceRequired(args, "members")
	if err != nil {
		return nil, err
	}

	form := formWithMembers(members)
	if len(form["members[]"]) == 0 {
		return nil, fmt.Errorf("members must include at least one valid user id")
	}
	form.Set("context_type", "project")
	form.Set("context", strconv.Itoa(projectID))

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.CreateMessageThread(ctx, form)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_create_message_thread",
			"base_url":    baseURL,
			"project_id":  projectID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	thread := mapOrNil(result["thread"])
	threadID := intFromAnyDefault(thread["id"], intFromAnyDefault(result["id"], 0))
	if threadID > 0 {
		_ = rememberProjectThread(userID, projectID, threadID, members)
	}

	return map[string]any{
		"status":      "success",
		"tool":        "client_create_message_thread",
		"base_url":    baseURL,
		"project_id":  projectID,
		"thread_id":   threadID,
		"request_id":  meta.RequestID,
		"http_status": meta.HTTPStatus,
		"result":      result,
	}, nil
}

func ClientSendThreadMessage(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	threadID, err := getRequiredInt(args, "thread_id")
	if err != nil {
		return nil, err
	}
	message := getString(args, "message")
	if message == "" {
		return nil, fmt.Errorf("message is required")
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.SendThreadMessage(ctx, threadID, message)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_send_thread_message",
			"base_url":    baseURL,
			"thread_id":   threadID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	return map[string]any{
		"status":      "success",
		"tool":        "client_send_thread_message",
		"base_url":    baseURL,
		"thread_id":   threadID,
		"request_id":  meta.RequestID,
		"http_status": meta.HTTPStatus,
		"result":      payload["result"],
	}, nil
}

func ClientGetThreadMessages(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	threadID, err := getRequiredInt(args, "thread_id")
	if err != nil {
		return nil, err
	}
	query := mapToQuery(args, []string{"limit", "offset"})

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.GetMessagesByThread(ctx, threadID, query)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_get_thread_messages",
			"base_url":    baseURL,
			"thread_id":   threadID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	rawMessages := listOrEmpty(result["messages"])
	messages := make([]map[string]any, 0, len(rawMessages))
	for _, raw := range rawMessages {
		row := mapOrNil(raw)
		if row == nil {
			continue
		}
		messages = append(messages, map[string]any{
			"message_id":   intFromAnyDefault(row["id"], 0),
			"thread_id":    intFromAnyDefault(row["thread_id"], 0),
			"from_user":    intFromAnyDefault(row["from_user"], 0),
			"message":      getString(row, "message"),
			"time_created": row["time_created"],
			"attachments":  row["attachments"],
			"parent_id":    row["parent_id"],
		})
	}

	return map[string]any{
		"status":        "success",
		"tool":          "client_get_thread_messages",
		"base_url":      baseURL,
		"thread_id":     threadID,
		"request_id":    meta.RequestID,
		"http_status":   meta.HTTPStatus,
		"message_count": len(messages),
		"messages":      messages,
		"users":         result["users"],
	}, nil
}
