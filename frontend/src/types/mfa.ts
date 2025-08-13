export interface MFASetupResponse {
  qr_code_url: string;
  secret: string;
  backup_codes: string[];
}

export interface MFASetupRequest {
  device_name: string;
}

export interface MFAVerifySetupRequest {
  code: string;
}

export interface MFAStatus {
  enabled: boolean;
  backup_codes_remaining: number;
  devices: MFADevice[];
}

export interface MFADevice {
  id: string;
  name: string;
  created_at: string;
  last_used?: string;
}

export interface RegenerateBackupCodesResponse {
  backup_codes: string[];
}