package config

import "testing"

func TestIsRegionEdition(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		edition  string
		want     bool
	}{
		{"default empty", "", "", false},
		{"central auto", "openapi-rdc.aliyuncs.com", "auto", false},
		{"devops aliyun central", "devops.aliyun.com", "", false},
		{"legacy sdk domain", "devops.cn-hangzhou.aliyuncs.com", "", false},
		{"region auto", "demeter-cn-shanghai.devops.aliyuncs.com", "", true},
		{"region explicit on central", "openapi-rdc.aliyuncs.com", "region", true},
		{"central explicit on region", "demeter-cn-shanghai.devops.aliyuncs.com", "central", false},
		{"region with scheme and slash", "https://demeter-cn-shanghai.devops.aliyuncs.com/", "auto", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Endpoint: tc.endpoint, Edition: tc.edition}
			if got := cfg.IsRegionEdition(); got != tc.want {
				t.Errorf("IsRegionEdition() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "region PAT without org id",
			cfg: Config{
				Endpoint:            "demeter-cn-shanghai.devops.aliyuncs.com",
				PersonalAccessToken: "pt-test",
			},
			wantErr: false,
		},
		{
			name: "central PAT without org id",
			cfg: Config{
				Endpoint:            "openapi-rdc.aliyuncs.com",
				PersonalAccessToken: "pt-test",
			},
			wantErr: true,
		},
		{
			name: "central PAT with org id",
			cfg: Config{
				Endpoint:            "openapi-rdc.aliyuncs.com",
				PersonalAccessToken: "pt-test",
				OrganizationID:      "org1",
			},
			wantErr: false,
		},
		{
			name: "region endpoint with access key requires org id",
			cfg: Config{
				Endpoint:        "demeter-cn-shanghai.devops.aliyuncs.com",
				AccessKeyID:     "ak",
				AccessKeySecret: "sk",
			},
			wantErr: true,
		},
		{
			name: "invalid edition rejected",
			cfg: Config{
				Endpoint:            "openapi-rdc.aliyuncs.com",
				Edition:             "unknown",
				PersonalAccessToken: "pt-test",
				OrganizationID:      "org1",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
