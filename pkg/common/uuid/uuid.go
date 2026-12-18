package uuid

import (
	"strings"

	guuid "github.com/google/uuid"
)

func GetUUID() string {

	u1 := guuid.New()
	return strings.Replace(u1.String(), "-", "", -1)

}
