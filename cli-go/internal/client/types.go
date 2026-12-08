package client

import (
	"encoding/json"
)

// Nodes decodes a GraphQL connection ({"nodes": [...]}) or a plain array, and
// always encodes as a plain array so -o json output stays flat.
type Nodes[T any] []T

func (n *Nodes[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*n = nil
		return nil
	}
	if len(b) > 0 && b[0] == '[' {
		var arr []T
		if err := json.Unmarshal(b, &arr); err != nil {
			return err
		}
		*n = arr
		return nil
	}
	var conn struct {
		Nodes []T `json:"nodes"`
	}
	if err := json.Unmarshal(b, &conn); err != nil {
		return err
	}
	*n = conn.Nodes
	return nil
}

type UserRef struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName,omitempty"`
	Email       string `json:"email,omitempty"`
}

type TeamRef struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type StateRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Color string `json:"color,omitempty"`
}

type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type LabelRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

type CycleRef struct {
	ID     string  `json:"id"`
	Number float64 `json:"number"`
	Name   string  `json:"name,omitempty"`
}

type IssueRef struct {
	ID         string    `json:"id"`
	Identifier string    `json:"identifier"`
	Title      string    `json:"title"`
	State      *StateRef `json:"state,omitempty"`
}

type Relation struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Issue        *IssueRef `json:"issue,omitempty"`
	RelatedIssue *IssueRef `json:"relatedIssue,omitempty"`
}

type Attachment struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Subtitle  string   `json:"subtitle,omitempty"`
	URL       string   `json:"url"`
	Source    any      `json:"source,omitempty"`
	CreatedAt string   `json:"createdAt,omitempty"`
	Creator   *UserRef `json:"creator,omitempty"`
}

type Issue struct {
	ID               string             `json:"id"`
	Identifier       string             `json:"identifier"`
	Number           float64            `json:"number,omitempty"`
	Title            string             `json:"title"`
	Description      *string            `json:"description,omitempty"`
	Priority         float64            `json:"priority"`
	PriorityLabel    string             `json:"priorityLabel"`
	Estimate         *float64           `json:"estimate,omitempty"`
	DueDate          string             `json:"dueDate,omitempty"`
	URL              string             `json:"url"`
	BranchName       string             `json:"branchName,omitempty"`
	CreatedAt        string             `json:"createdAt"`
	UpdatedAt        string             `json:"updatedAt"`
	StartedAt        string             `json:"startedAt,omitempty"`
	CompletedAt      string             `json:"completedAt,omitempty"`
	CanceledAt       string             `json:"canceledAt,omitempty"`
	ArchivedAt       string             `json:"archivedAt,omitempty"`
	Trashed          bool               `json:"trashed,omitempty"`
	State            *StateRef          `json:"state,omitempty"`
	Team             *TeamRef           `json:"team,omitempty"`
	Assignee         *UserRef           `json:"assignee,omitempty"`
	Creator          *UserRef           `json:"creator,omitempty"`
	Project          *NamedRef          `json:"project,omitempty"`
	ProjectMilestone *NamedRef          `json:"projectMilestone,omitempty"`
	Cycle            *CycleRef          `json:"cycle,omitempty"`
	Parent           *IssueRef          `json:"parent,omitempty"`
	Labels           Nodes[LabelRef]    `json:"labels"`
	Children         Nodes[IssueRef]    `json:"children,omitempty"`
	Relations        Nodes[Relation]    `json:"relations,omitempty"`
	InverseRelations Nodes[Relation]    `json:"inverseRelations,omitempty"`
	Attachments      Nodes[Attachment]  `json:"attachments,omitempty"`
	Subscribers      Nodes[UserRef]     `json:"subscribers,omitempty"`
	Comments         Nodes[CommentLite] `json:"comments,omitempty"`
}

type CommentLite struct {
	ID        string   `json:"id"`
	Body      string   `json:"body"`
	CreatedAt string   `json:"createdAt"`
	User      *UserRef `json:"user,omitempty"`
}

type Comment struct {
	ID         string    `json:"id"`
	Body       string    `json:"body"`
	URL        string    `json:"url,omitempty"`
	CreatedAt  string    `json:"createdAt"`
	UpdatedAt  string    `json:"updatedAt,omitempty"`
	EditedAt   string    `json:"editedAt,omitempty"`
	ResolvedAt string    `json:"resolvedAt,omitempty"`
	User       *UserRef  `json:"user,omitempty"`
	Issue      *IssueRef `json:"issue,omitempty"`
	Parent     *struct {
		ID string `json:"id"`
	} `json:"parent,omitempty"`
}

type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Active      bool   `json:"active"`
	Admin       bool   `json:"admin"`
	Guest       bool   `json:"guest"`
	IsMe        bool   `json:"isMe,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
	Title       string `json:"title,omitempty"`
	URL         string `json:"url,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	LastSeen    string `json:"lastSeen,omitempty"`
}

type Organization struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	URLKey     string  `json:"urlKey"`
	UserCount  float64 `json:"userCount"`
	CreatedAt  string  `json:"createdAt,omitempty"`
	LogoURL    string  `json:"logoUrl,omitempty"`
	GitBranch  string  `json:"gitBranchFormat,omitempty"`
	Roadmap    bool    `json:"roadmapEnabled"`
	SAMLEnable bool    `json:"samlEnabled"`
}

type Team struct {
	ID            string    `json:"id"`
	Key           string    `json:"key"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	Private       bool      `json:"private"`
	Timezone      string    `json:"timezone,omitempty"`
	IssueCount    float64   `json:"issueCount"`
	CyclesEnabled bool      `json:"cyclesEnabled"`
	TriageEnabled bool      `json:"triageEnabled"`
	CreatedAt     string    `json:"createdAt,omitempty"`
	ArchivedAt    string    `json:"archivedAt,omitempty"`
	ActiveCycle   *CycleRef `json:"activeCycle,omitempty"`
	Parent        *TeamRef  `json:"parent,omitempty"`
}

type WorkflowState struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Color       string   `json:"color"`
	Position    float64  `json:"position"`
	Description string   `json:"description,omitempty"`
	Team        *TeamRef `json:"team,omitempty"`
}

type Label struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Color       string    `json:"color"`
	Description string    `json:"description,omitempty"`
	IsGroup     bool      `json:"isGroup"`
	Parent      *NamedRef `json:"parent,omitempty"`
	Team        *TeamRef  `json:"team,omitempty"`
	CreatedAt   string    `json:"createdAt,omitempty"`
	ArchivedAt  string    `json:"archivedAt,omitempty"`
}

type Cycle struct {
	ID          string   `json:"id"`
	Number      float64  `json:"number"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	StartsAt    string   `json:"startsAt"`
	EndsAt      string   `json:"endsAt"`
	CompletedAt string   `json:"completedAt,omitempty"`
	Progress    float64  `json:"progress"`
	IsActive    bool     `json:"isActive"`
	IsFuture    bool     `json:"isFuture"`
	IsPast      bool     `json:"isPast"`
	IsNext      bool     `json:"isNext"`
	IsPrevious  bool     `json:"isPrevious"`
	Team        *TeamRef `json:"team,omitempty"`
}

type ProjectStatus struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type Project struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	SlugID        string           `json:"slugId"`
	Description   string           `json:"description,omitempty"`
	Content       *string          `json:"content,omitempty"`
	URL           string           `json:"url"`
	Icon          string           `json:"icon,omitempty"`
	Color         string           `json:"color,omitempty"`
	State         string           `json:"state,omitempty"`
	Status        *ProjectStatus   `json:"status,omitempty"`
	Priority      float64          `json:"priority"`
	PriorityLabel string           `json:"priorityLabel,omitempty"`
	Health        string           `json:"health,omitempty"`
	Progress      float64          `json:"progress"`
	StartDate     string           `json:"startDate,omitempty"`
	TargetDate    string           `json:"targetDate,omitempty"`
	CreatedAt     string           `json:"createdAt,omitempty"`
	UpdatedAt     string           `json:"updatedAt,omitempty"`
	CompletedAt   string           `json:"completedAt,omitempty"`
	CanceledAt    string           `json:"canceledAt,omitempty"`
	ArchivedAt    string           `json:"archivedAt,omitempty"`
	Lead          *UserRef         `json:"lead,omitempty"`
	Teams         Nodes[TeamRef]   `json:"teams,omitempty"`
	Members       Nodes[UserRef]   `json:"members,omitempty"`
	Milestones    Nodes[Milestone] `json:"projectMilestones,omitempty"`
}

type Milestone struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	TargetDate  string    `json:"targetDate,omitempty"`
	Progress    float64   `json:"progress"`
	Status      string    `json:"status,omitempty"`
	SortOrder   float64   `json:"sortOrder"`
	Project     *NamedRef `json:"project,omitempty"`
}

type ProjectUpdate struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	Health    string    `json:"health"`
	URL       string    `json:"url,omitempty"`
	CreatedAt string    `json:"createdAt"`
	EditedAt  string    `json:"editedAt,omitempty"`
	User      *UserRef  `json:"user,omitempty"`
	Project   *NamedRef `json:"project,omitempty"`
}

type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	SlugID    string    `json:"slugId"`
	Content   *string   `json:"content,omitempty"`
	URL       string    `json:"url"`
	Icon      string    `json:"icon,omitempty"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
	Creator   *UserRef  `json:"creator,omitempty"`
	UpdatedBy *UserRef  `json:"updatedBy,omitempty"`
	Project   *NamedRef `json:"project,omitempty"`
	Issue     *IssueRef `json:"issue,omitempty"`
	Team      *TeamRef  `json:"team,omitempty"`
}

type Initiative struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	SlugID      string          `json:"slugId,omitempty"`
	Description string          `json:"description,omitempty"`
	Content     *string         `json:"content,omitempty"`
	Status      string          `json:"status"`
	Health      string          `json:"health,omitempty"`
	TargetDate  string          `json:"targetDate,omitempty"`
	URL         string          `json:"url"`
	CreatedAt   string          `json:"createdAt,omitempty"`
	UpdatedAt   string          `json:"updatedAt,omitempty"`
	Owner       *UserRef        `json:"owner,omitempty"`
	Projects    Nodes[NamedRef] `json:"projects,omitempty"`
}

type Webhook struct {
	ID             string   `json:"id"`
	Label          string   `json:"label,omitempty"`
	URL            string   `json:"url"`
	Enabled        bool     `json:"enabled"`
	ResourceTypes  []string `json:"resourceTypes"`
	AllPublicTeams bool     `json:"allPublicTeams"`
	Secret         string   `json:"secret,omitempty"`
	CreatedAt      string   `json:"createdAt,omitempty"`
	UpdatedAt      string   `json:"updatedAt,omitempty"`
	Team           *TeamRef `json:"team,omitempty"`
	Creator        *UserRef `json:"creator,omitempty"`
}

type CustomView struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Shared      bool     `json:"shared"`
	SlugID      string   `json:"slugId,omitempty"`
	ModelName   string   `json:"modelName,omitempty"`
	CreatedAt   string   `json:"createdAt,omitempty"`
	UpdatedAt   string   `json:"updatedAt,omitempty"`
	Team        *TeamRef `json:"team,omitempty"`
	Owner       *UserRef `json:"owner,omitempty"`
	FilterData  any      `json:"filterData,omitempty"`
}

type Notification struct {
	ID             string    `json:"id"`
	Type           string    `json:"type"`
	Category       string    `json:"category,omitempty"`
	CreatedAt      string    `json:"createdAt"`
	ReadAt         string    `json:"readAt,omitempty"`
	SnoozedUntilAt string    `json:"snoozedUntilAt,omitempty"`
	ArchivedAt     string    `json:"archivedAt,omitempty"`
	Actor          *UserRef  `json:"actor,omitempty"`
	Issue          *IssueRef `json:"issue,omitempty"`
	Comment        *struct {
		ID   string `json:"id"`
		Body string `json:"body"`
	} `json:"comment,omitempty"`
	Project *NamedRef `json:"project,omitempty"`
}

type RateLimit struct {
	Identifier string           `json:"identifier,omitempty"`
	Kind       string           `json:"kind"`
	Limits     []RateLimitEntry `json:"limits"`
}

type RateLimitEntry struct {
	Type            string  `json:"type"`
	AllowedAmount   float64 `json:"allowedAmount"`
	RemainingAmount float64 `json:"remainingAmount"`
	RequestedAmount float64 `json:"requestedAmount"`
	Period          float64 `json:"period"`
	Reset           float64 `json:"reset"`
}
