// ─── Device ────────────────────────────────────────────────────────────────

export interface Device {
  id: string;
  profile_id: string;
  name: string;
  manufacturer: string;
  model_code: string;
  resolution_width: number;
  resolution_height: number;
  density: number;
  ram: number;
  storage: number;
  android_version: string;
  api_level: number;
  cpu_cores: number;
  has_notch: boolean;
  notch_type: string;
  orientation_support: string[];
  chipset: string;
  gpu: string;
  battery_mah: number;
  charging_watts: number;
  display_size_inches: number;
  display_type: string;
  refresh_rate_hz: number;
  peak_brightness_nits: number;
  camera_rear_main: string;
  camera_rear_ultrawide: string;
  camera_rear_macro: string;
  camera_front: string;
  video_modes: string[];
  camera_back_mode: string;
  camera_front_mode: string;
  ip_rating: string;
  weight_grams: number;
  release_year: number;
  one_ui_version: string;
  description: string;
  is_replica: boolean;
  created_at: string;
  updated_at: string;
}

export interface LaunchDeviceInput {
  name: string;
  system_image: string;
  apk_id?: string; // optional — app installed automatically once the emulator boots
  auto_launch?: boolean; // open the app after install
}

// ─── Emulator ──────────────────────────────────────────────────────────────

export type EmulatorStatus =
  | "creating"
  | "stopped"
  | "booting"
  | "running"
  | "failed";

export interface Emulator {
  id: string;
  profile_id: string;
  name: string;
  avd_name: string;
  system_image?: string;
  status: EmulatorStatus;
  serial_id?: string;
  adb_port?: number;
  console_port?: number;
  grpc_port?: number;
  process_id?: number;
  created_at: string;
  updated_at: string;
}

export interface CreateEmulatorInput {
  profile_id: string;
  name: string;
  system_image: string;
}

export interface EmulatorMetrics {
  emulator_id: string;
  cpu_percent: number;
  ram_used_mb: number;
  ram_total_mb: number;
  disk_used_gb: number;
  disk_total_gb: number;
  collected_at: string;
}

// ─── Media / Camera ──────────────────────────────────────────────────────────

export type CameraSource = "system" | "emulated" | "virtualscene" | "none";

export interface PushedFile {
  remote_path: string;
  filename: string;
  kind: string;
}

export interface Webcam {
  name: string;
  description: string;
}

// ─── Session ───────────────────────────────────────────────────────────────

export type SessionStatus = "active" | "stopped" | "expired";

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

// ─── APK ───────────────────────────────────────────────────────────────────

export interface APK {
  id: string;
  filename: string;
  file_path: string;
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

// ─── Screenshot ────────────────────────────────────────────────────────────

export interface Screenshot {
  id: string;
  emulator_id: string;
  session_id?: string;
  filename: string;
  file_path: string;
  size_bytes: number;
  created_at: string;
}

// ─── Recording ─────────────────────────────────────────────────────────────

export type RecordingStatus = "recording" | "stopped" | "failed";

export interface Recording {
  id: string;
  emulator_id: string;
  session_id?: string;
  status: RecordingStatus;
  filename: string;
  file_path: string;
  size_bytes: number;
  duration_seconds: number;
  started_at: string;
  stopped_at?: string;
  created_at: string;
}

// ─── Logcat ────────────────────────────────────────────────────────────────

export interface LogLine {
  level: string;
  tag: string;
  message: string;
  pid: number;
  tid: number;
  timestamp: string;
}

// ─── WebSocket Events ──────────────────────────────────────────────────────

export type WsEventType =
  | "emulator.started"
  | "emulator.stopped"
  | "emulator.failed"
  | "emulator.booting"
  | "emulator.created"
  | "emulator.metrics"
  | "apk.installed"
  | "apk.uninstalled"
  | "log.received"
  | "recording.started"
  | "recording.stopped";

export interface WsEvent<T = unknown> {
  type: WsEventType;
  payload: T;
}

// ─── API Responses ─────────────────────────────────────────────────────────

export interface ApiListResponse<T> {
  data: T[];
  total: number;
}

export interface ApiItemResponse<T> {
  data: T;
}

export interface ApiErrorResponse {
  code: string;
  message: string;
  detail?: string;
}

// ─── Input Commands ────────────────────────────────────────────────────────

export type InputType = "keyevent" | "tap" | "swipe" | "text";

export interface InputCommand {
  type: InputType;
  key_code?: number;
  x?: number;
  y?: number;
  x2?: number;
  y2?: number;
  text?: string;
}

// ─── Key Codes ─────────────────────────────────────────────────────────────

export const KeyCode = {
  HOME: 3,
  BACK: 4,
  RECENT_APPS: 187,
  VOLUME_UP: 24,
  VOLUME_DOWN: 25,
  POWER: 26,
} as const;
