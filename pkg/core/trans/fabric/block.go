package fabric

import (
	"encoding/base64"
	"fmt"
	"github.com/golang/protobuf/proto"
	"github.com/hyperledger/fabric-config/protolator"
	"github.com/hyperledger/fabric-protos-go/common"
	"strings"
)

func ConvertToBlock(blockData string) (*common.Block, error) {

	blockBytes, err := base64.StdEncoding.DecodeString(blockData)
	if err != nil {
		return nil, fmt.Errorf("convert block data has error: %w", err)
	}
	block := &common.Block{}

	err = proto.Unmarshal(blockBytes, block)
	if err != nil {
		return nil, fmt.Errorf("convert block bytes has error: %w", err)
	}

	return block, nil
}

func ConvertBlockToJson(block *common.Block) (string, error) {

	var sb strings.Builder

	err := protolator.DeepMarshalJSON(&sb, block)
	if err != nil {
		return "", err
	}

	return sb.String(), err

}
