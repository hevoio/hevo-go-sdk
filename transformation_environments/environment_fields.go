package transformationenvironments

// environmentFields are the settings of an environment's create and update, which take the same
// body.
type environmentFields struct {
	name             *string
	environmentType  *string
	useCustomBranch  *bool
	customBranchName *string
	defaultSchema    *string
	destinationID    *int64
}

func (f *environmentFields) request() *environmentRequest {
	return &environmentRequest{
		Name:             f.name,
		Type:             f.environmentType,
		UseCustomBranch:  f.useCustomBranch,
		CustomBranchName: f.customBranchName,
		DefaultSchema:    f.defaultSchema,
		DestinationID:    f.destinationID,
	}
}
