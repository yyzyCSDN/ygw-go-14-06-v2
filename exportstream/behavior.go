package exportstream

import (
	"fmt"
)

type ExportSink interface {
	Write([]byte) error
	Close() error
}

func ExportData(sink ExportSink, data []byte) (err error) {
	defer func() {
		closeErr := sink.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("close export: %w", closeErr)
		}
	}()
	if writeErr := sink.Write(data); writeErr != nil {
		return fmt.Errorf("write export: %w", writeErr)
	}
	return nil
}
