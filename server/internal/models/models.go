package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin   Role = "ADMIN"
	RoleManager Role = "MANAGER"
	RoleWorker  Role = "WORKER"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"unique;not null" json:"username"`
	Password  string         `json:"-"` // Hide password in JSON responses
	Role      Role           `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type RepairStatus string

const (
	StatusNotStarted RepairStatus = "NOT_STARTED"
	StatusInProgress RepairStatus = "IN_PROGRESS"
	StatusCompleted  RepairStatus = "COMPLETED"
)

type Repair struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	CustomerName     string         `gorm:"not null" json:"customer_name"`
	CustomerPhone    string         `gorm:"not null" json:"customer_phone"`
	VehicleModel     string         `gorm:"not null" json:"vehicle_model"`
	PlateNumber      string         `gorm:"not null" json:"plate_number"`
	IssueDescription string         `gorm:"not null" json:"issue_description"`
	Status           RepairStatus   `gorm:"default:'NOT_STARTED'" json:"status"`
	AssignedToID     *uint          `json:"assigned_to_id"`
	AssignedTo       *User          `gorm:"foreignKey:AssignedToID" json:"assigned_to,omitempty"`
	StartedAt        *time.Time     `json:"started_at"`
	CompletedAt      *time.Time     `json:"completed_at"`
	WorkSummary      string         `json:"work_summary"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
