// Mirror of apps/frontend/src/types/index.ts
// Kept in sync manually — Phase 6 will generate these from Go structs via openapi-typescript

export type EmulatorStatus = "creating" | "stopped" | "booting" | "running" | "failed";
export type SessionStatus = "active" | "stopped" | "expired";

export interface DeviceProfile {
  id: string;
  name: string;
  manufacturer: string;
  resolution_width: number;
  resolution_height: number;
  density: number;
  ram: number;
  storage: number;
  android_version: string;
  api_level: number;
  cpu_cores: number;
  has_notch: boolean;
  notch_type?: string;
  orientation_support: string[];
  is_default: boolean;
  created_at: string;
  updated_at: string;
}

export interface Emulator {
  id: string;
  profile_id: string;
  name: string;
  avd_name: string;
  status: EmulatorStatus;
  serial_id?: string;
  adb_port?: number;
  console_port?: number;
  process_id?: number;
  created_at: string;
  updated_at: string;
}

export interface APK {
  id: string;
  filename: string;
  package_name: string;
  app_name?: string;
  version_name: string;
  version_code: number;
  min_sdk: number;
  target_sdk: number;
  size_bytes: number;
  sha256: string;
  created_at: string;
  updated_at: string;
}

export interface Session {
  id: string;
  emulator_id: string;
  status: SessionStatus;
  started_at?: string;
  stopped_at?: string;
  duration_seconds?: number;
  created_at: string;
  updated_at: string;
}
