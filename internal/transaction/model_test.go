package transaction

import "testing"

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{
			name: "valid transaction",
			tx: Transaction{
				Hash:     "0xabc123",
				From:     "0x1111111111111111111111111111111111111111",
				To:       "0x2222222222222222222222222222222222222222",
				ValueWei: "1000000000000000000",
				BlockNum: 123456,
			},
			wantErr: false,
		},
		{
			name: "empty hash",
			tx: Transaction{
				From:     "0x111",
				To:       "0x222",
				ValueWei: "100",
				BlockNum: 123456,
			},
			wantErr: true,
		},
		{
			name: "invalid value",
			tx: Transaction{
				Hash:     "0xabc123",
				From:     "0x111",
				To:       "0x222",
				ValueWei: "abc",
				BlockNum: 123456,
			},
			wantErr: true,
		},
		{
			name: "negative value",
			tx: Transaction{
				Hash:     "0xabc123",
				From:     "0x111",
				To:       "0x222",
				ValueWei: "-100",
				BlockNum: 123456,
			},
			wantErr: true,
		},
		{
			name: "zero block number",
			tx: Transaction{
				Hash:     "0xabc123",
				From:     "0x111",
				To:       "0x222",
				ValueWei: "100",
				BlockNum: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
