package local

import (
	"backend/src/shared"
)

func ClearAppContext(appCtx *shared.AppContext) error {
	err := appCtx.ConfigTable.DeleteTable().Run(appCtx.Context)
	if err != nil {
		return err
	}

	return nil
}
