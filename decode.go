package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type eventLog struct {
	Topics []common.Hash  `json:"topics"`
	Data   *hexutil.Bytes `json:"data"`
}

type field struct {
	name, value string
}

type decoded struct {
	signature string
	fields    []field
}

// Round-trip the encoding: an ABI with fewer data fields could otherwise
// successfully unpack a prefix and silently ignore the rest of the log.
func unpack(args abi.Arguments, data []byte) ([]any, error) {
	values, err := args.Unpack(data)
	if err != nil {
		return nil, err
	}
	encoded, err := args.Pack(values...)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(encoded, data) {
		return nil, fmt.Errorf("payload does not match canonical ABI encoding")
	}
	return values, nil
}

func display(value any) (string, error) {
	switch v := value.(type) {
	case common.Address:
		return v.Hex(), nil
	case []byte:
		return hexutil.Encode(v), nil
	default:
		// JSON keeps integers exact and strings (including control characters) quoted.
		b, err := json.Marshal(value)
		return string(b), err
	}
}

func indexedValue(arg abi.Argument, topic common.Hash) (string, error) {
	switch arg.Type.T {
	case abi.ArrayTy, abi.SliceTy, abi.TupleTy, abi.BytesTy, abi.StringTy:
		return "keccak256 " + topic.Hex(), nil
	}
	values, err := unpack(abi.Arguments{{Type: arg.Type}}, topic[:])
	if err != nil {
		return "", err
	}
	return display(values[0])
}

func decode(contract abi.ABI, log eventLog) (decoded, error) {
	var event *abi.Event
	for _, candidate := range contract.Events {
		if candidate.Anonymous || candidate.ID != log.Topics[0] {
			continue
		}
		if event != nil {
			return decoded{}, fmt.Errorf("multiple event definitions match topic0")
		}
		event = &candidate
	}
	if event == nil {
		return decoded{}, fmt.Errorf("no non-anonymous event matches topic0")
	}
	plain := event.Inputs.NonIndexed()
	indexedCount := len(event.Inputs) - len(plain)
	if len(log.Topics)-1 != indexedCount {
		return decoded{}, fmt.Errorf("%s expects %d indexed topics, got %d", event.Sig, indexedCount, len(log.Topics)-1)
	}
	values, err := unpack(plain, *log.Data)
	if err != nil {
		return decoded{}, fmt.Errorf("%s data: %w", event.Sig, err)
	}
	result := decoded{signature: event.Sig}
	topic, data := 1, 0
	for _, arg := range event.Inputs {
		var value string
		if arg.Indexed {
			value, err = indexedValue(arg, log.Topics[topic])
			topic++
		} else {
			value, err = display(values[data])
			data++
		}
		if err != nil {
			return decoded{}, fmt.Errorf("%s field %s: %w", event.Sig, arg.Name, err)
		}
		result.fields = append(result.fields, field{arg.Name, value})
	}
	return result, nil
}
