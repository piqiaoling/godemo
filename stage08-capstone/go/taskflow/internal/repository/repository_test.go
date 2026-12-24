package repository

import (
	"context"
	"testing"
	"time"

	"godemo/stage08-capstone/go/taskflow/internal/model"
)

func TestTaskTagsAndStats(t *testing.T) {
	repo, err := Open("file:tf_repo_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	ctx := context.Background()

	u, err := repo.CreateUser(ctx, "r@test.com", "R", "hash")
	if err != nil {
		t.Fatal(err)
	}
	due := time.Now().UTC().Add(-time.Hour)
	task, err := repo.CreateTask(ctx, model.Task{
		UserID: u.ID, Title: "t1", Status: model.StatusTodo, DueAt: &due,
	}, []string{"work", "go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(task.Tags) != 2 {
		t.Fatalf("创建时标签 = %v", task.Tags)
	}
	status := model.StatusCompleted
	tags := []string{"work"}
	updated, err := repo.UpdateTask(ctx, u.ID, task.ID, TaskPatch{Status: &status, Tags: &tags})
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Tags) != 1 || updated.Tags[0] != "work" {
		t.Fatalf("更新后标签 = %v", updated.Tags)
	}
	stats, err := repo.Stats(ctx, u.ID)
	if err != nil || stats.CompletedToday != 1 || stats.Overdue != 0 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}
	p, err := repo.ListTasks(ctx, u.ID, ListFilter{Tag: "work", Status: model.StatusCompleted})
	if err != nil || p.Total != 1 || len(p.Items) != 1 || len(p.Items[0].Tags) != 1 {
		t.Fatalf("ListTasks = %+v, %v", p, err)
	}
}
