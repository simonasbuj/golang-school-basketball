package dto


type CreateTeamDTO struct {
	SeasonID    int32  	`json:"season_id" validate:"required"`
	Name 		string 	`json:"name" validate:"required"`
}
