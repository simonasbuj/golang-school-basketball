package dto


type CreateTeamDTO struct {
	Name 		string 	`json:"name" validate:"required"`
}
