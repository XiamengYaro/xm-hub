package db

import (
	"context"
	"testing"
	"time"

	"xm-hub/internal/model"
)

func TestMigrationsIdempotentAndSeedDefaults(t *testing.T) {
	sqlDB, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer sqlDB.Close()

	store := NewStore(sqlDB)
	ctx := context.Background()

	if err := store.SeedDefaults(ctx, true, "Test-NAS", "192.168.1.10"); err != nil {
		t.Fatalf("SeedDefaults 1st call failed: %v", err)
	}
	// Running a second time must be idempotent
	if err := store.SeedDefaults(ctx, true, "Test-NAS", "192.168.1.10"); err != nil {
		t.Fatalf("SeedDefaults 2nd call failed: %v", err)
	}

	ws, err := store.ListWorkspaces(ctx)
	if err != nil || len(ws) != 1 || ws[0].Name != "总览" {
		t.Fatalf("unexpected workspaces: %+v, err=%v", ws, err)
	}

	groups, err := store.ListGroups(ctx)
	if err != nil || len(groups) != 2 {
		t.Fatalf("unexpected groups: %+v, err=%v", groups, err)
	}

	services, err := store.ListServices(ctx)
	if err != nil || len(services) != 1 || services[0].WidgetType != "host_stats" || services[0].CardSize != "2x2" {
		t.Fatalf("unexpected seeded services: %+v, err=%v", services, err)
	}

	hosts, err := store.ListHosts(ctx)
	if err != nil || len(hosts) != 1 || hosts[0].ID != "local" {
		t.Fatalf("unexpected seeded hosts: %+v, err=%v", hosts, err)
	}
}

func TestWorkspaceGroupServiceAndAtomicReorder(t *testing.T) {
	sqlDB, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer sqlDB.Close()

	store := NewStore(sqlDB)
	ctx := context.Background()

	ws, err := store.CreateWorkspace(ctx, model.Workspace{Name: "Media", Icon: "Film"})
	if err != nil {
		t.Fatalf("CreateWorkspace: %v", err)
	}
	gA, err := store.CreateGroup(ctx, model.Group{WorkspaceID: ws.ID, Name: "Group A", SortOrder: 0})
	if err != nil {
		t.Fatalf("CreateGroup A: %v", err)
	}
	gB, err := store.CreateGroup(ctx, model.Group{WorkspaceID: ws.ID, Name: "Group B", SortOrder: 1})
	if err != nil {
		t.Fatalf("CreateGroup B: %v", err)
	}

	s1, err := store.CreateService(ctx, model.Service{
		GroupID:     gA.ID,
		Name:        "Jellyfin",
		InternalURL: "http://192.168.1.10:8096",
		SortOrder:   0,
	})
	if err != nil {
		t.Fatalf("CreateService s1: %v", err)
	}
	s2, err := store.CreateService(ctx, model.Service{
		GroupID:     gA.ID,
		Name:        "Plex",
		InternalURL: "http://192.168.1.10:32400",
		SortOrder:   1,
	})
	if err != nil {
		t.Fatalf("CreateService s2: %v", err)
	}

	// Atomically move s1 to Group B and update sort_orders
	err = store.ReorderServices(ctx, []model.ReorderItem{
		{ID: s2.ID, GroupID: gA.ID, SortOrder: 0},
		{ID: s1.ID, GroupID: gB.ID, SortOrder: 0},
	})
	if err != nil {
		t.Fatalf("ReorderServices: %v", err)
	}

	gotS1, err := store.GetService(ctx, s1.ID)
	if err != nil || gotS1.GroupID != gB.ID || gotS1.SortOrder != 0 {
		t.Fatalf("expected s1 moved to gB, got %+v, err=%v", gotS1, err)
	}
	gotS2, err := store.GetService(ctx, s2.ID)
	if err != nil || gotS2.GroupID != gA.ID || gotS2.SortOrder != 0 {
		t.Fatalf("expected s2 in gA at order 0, got %+v, err=%v", gotS2, err)
	}
}

func TestMetricSamplingAndPruning(t *testing.T) {
	sqlDB, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer sqlDB.Close()

	store := NewStore(sqlDB)
	ctx := context.Background()

	if err := store.UpsertLocalHost(ctx, "NAS", "192.168.1.10", false); err != nil {
		t.Fatalf("UpsertLocalHost: %v", err)
	}

	now := time.Now().Unix()
	if err := store.InsertMetricSample(ctx, model.HostMetricSample{
		HostID: "local", CPUPct: 12.5, MemPct: 40, DiskPct: 50, TSUnix: now - 7200,
	}); err != nil {
		t.Fatalf("InsertMetricSample old: %v", err)
	}
	if err := store.InsertMetricSample(ctx, model.HostMetricSample{
		HostID: "local", CPUPct: 25.0, MemPct: 45, DiskPct: 51, TSUnix: now - 60,
	}); err != nil {
		t.Fatalf("InsertMetricSample recent: %v", err)
	}

	if err := store.PruneOldMetricSamples(ctx, now-3600); err != nil {
		t.Fatalf("PruneOldMetricSamples: %v", err)
	}

	samples, err := store.QueryMetricSamples(ctx, "local", now-86400)
	if err != nil || len(samples) != 1 || samples[0].CPUPct != 25.0 {
		t.Fatalf("unexpected remaining samples: %+v, err=%v", samples, err)
	}
}

func TestV11MigrationNewWidgetsProbeSamplesAlertsAndWOL(t *testing.T) {
	sqlDB, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer sqlDB.Close()

	store := NewStore(sqlDB)
	ctx := context.Background()

	ws, _ := store.CreateWorkspace(ctx, model.Workspace{Name: "总览"})
	grp, _ := store.CreateGroup(ctx, model.Group{WorkspaceID: ws.ID, Name: "组件"})

	frpSvc, err := store.CreateService(ctx, model.Service{
		GroupID:    grp.ID,
		Name:       "FRP 状态",
		WidgetType: "frp_stats",
		CardSize:   "2x1",
		IsPublic:   true,
	})
	if err != nil || !frpSvc.IsPublic || frpSvc.WidgetType != "frp_stats" {
		t.Fatalf("CreateService frp_stats failed: %+v err=%v", frpSvc, err)
	}

	days := 12
	now := time.Now().Unix()
	if err := store.InsertProbeSample(ctx, model.ServiceProbeSample{
		ServiceID:    frpSvc.ID,
		Up:           true,
		LatencyMs:    18,
		StatusCode:   200,
		CertDaysLeft: &days,
		TSUnix:       now,
	}); err != nil {
		t.Fatalf("InsertProbeSample: %v", err)
	}
	pSamples, err := store.QueryProbeSamples(ctx, frpSvc.ID, now-60)
	if err != nil || len(pSamples) != 1 || pSamples[0].CertDaysLeft == nil || *pSamples[0].CertDaysLeft != 12 {
		t.Fatalf("unexpected probe samples: %+v err=%v", pSamples, err)
	}

	if err := store.InsertAlertEvent(ctx, model.AlertEvent{
		RuleKey:      "host:local:offline",
		Level:        "critical",
		Source:       "host",
		Title:        "主机离线",
		Message:      "NAS 离线",
		SentChannels: []string{"feishu"},
	}); err != nil {
		t.Fatalf("InsertAlertEvent: %v", err)
	}
	evs, err := store.ListAlertEvents(ctx, 10)
	if err != nil || len(evs) != 1 || evs[0].Title != "主机离线" {
		t.Fatalf("unexpected alert events: %+v err=%v", evs, err)
	}

	wd, err := store.CreateWOLDevice(ctx, model.WOLDevice{
		Name:    "Gaming-PC",
		MacAddr: "AA:BB:CC:DD:EE:FF",
	})
	if err != nil || wd.Port != 9 {
		t.Fatalf("CreateWOLDevice: %+v err=%v", wd, err)
	}
	if err := store.DeleteWOLDevice(ctx, wd.ID); err != nil {
		t.Fatalf("DeleteWOLDevice: %v", err)
	}
}
