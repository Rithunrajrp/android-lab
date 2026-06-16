import axios, { type AxiosError } from "axios";
import type {
  ApiErrorResponse,
  ApiItemResponse,
  ApiListResponse,
  APK,
  CreateEmulatorInput,
  Device,
  LaunchDeviceInput,
  Emulator,
  EmulatorMetrics,
  InputCommand,
  CameraSource,
  PushedFile,
  Webcam,
  Recording,
  Screenshot,
  Session,
} from "@/types";

export const http = axios.create({
  baseURL: "/api/v1",
  timeout: 30_000,
  headers: { "Content-Type": "application/json" },
});

// ─── Error normalisation ───────────────────────────────────────────────────

export class ApiError extends Error {
  code: string;
  detail?: string;
  status: number;

  constructor(status: number, body: ApiErrorResponse) {
    super(body.message);
    this.code = body.code;
    this.detail = body.detail;
    this.status = status;
    this.name = "ApiError";
  }
}

function handleAxiosError(err: unknown): never {
  const axiosErr = err as AxiosError<ApiErrorResponse>;
  if (axiosErr.response) {
    throw new ApiError(axiosErr.response.status, axiosErr.response.data);
  }
  throw err;
}

// ─── Devices ──────────────────────────────────────────────────────────────

export const devicesApi = {
  list: async (): Promise<Device[]> => {
    try {
      const { data } = await http.get<ApiListResponse<Device>>("/devices");
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  getById: async (id: string): Promise<Device> => {
    try {
      const { data } = await http.get<ApiItemResponse<Device>>(`/devices/${id}`);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  launch: async (id: string, input: LaunchDeviceInput): Promise<Emulator> => {
    try {
      const { data } = await http.post<ApiItemResponse<Emulator>>(`/devices/${id}/launch`, input);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },
};

// ─── Emulators ────────────────────────────────────────────────────────────

export const emulatorsApi = {
  list: async (): Promise<Emulator[]> => {
    try {
      const { data } = await http.get<ApiListResponse<Emulator>>("/emulators");
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  getById: async (id: string): Promise<Emulator> => {
    try {
      const { data } = await http.get<ApiItemResponse<Emulator>>(`/emulators/${id}`);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  create: async (input: CreateEmulatorInput): Promise<Emulator> => {
    try {
      const { data } = await http.post<ApiItemResponse<Emulator>>("/emulators", input);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  start: async (id: string, noWindow?: boolean): Promise<Emulator> => {
    try {
      const { data } = await http.post<ApiItemResponse<Emulator>>(`/emulators/${id}/start`, {
        no_window: noWindow ?? false,
      });
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  stop: async (id: string): Promise<void> => {
    try {
      await http.post(`/emulators/${id}/stop`);
    } catch (e) {
      handleAxiosError(e);
    }
  },

  delete: async (id: string): Promise<void> => {
    try {
      await http.delete(`/emulators/${id}`);
    } catch (e) {
      handleAxiosError(e);
    }
  },

  getMetrics: async (id: string): Promise<EmulatorMetrics> => {
    try {
      const { data } = await http.get<ApiItemResponse<EmulatorMetrics>>(`/emulators/${id}/metrics`);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  screenshot: async (id: string): Promise<Blob> => {
    try {
      const { data } = await http.get(`/emulators/${id}/screenshot`, {
        responseType: "blob",
      });
      return data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  sendInput: async (id: string, cmd: InputCommand): Promise<void> => {
    try {
      await http.post(`/emulators/${id}/input`, cmd);
    } catch (e) {
      handleAxiosError(e);
    }
  },

  // Push a media/file to a running device. `kind`: image|video|audio|other.
  pushFile: async (id: string, file: File, kind?: string): Promise<PushedFile> => {
    try {
      const form = new FormData();
      form.append("file", file);
      if (kind) form.append("kind", kind);
      const { data } = await http.post<ApiItemResponse<PushedFile>>(
        `/emulators/${id}/files`,
        form,
        { headers: { "Content-Type": "multipart/form-data" }, timeout: 120_000 }
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  // Switch the device camera source. "system" = host webcam passthrough.
  // Restarts the emulator so the change takes effect.
  setCamera: async (id: string, source: CameraSource): Promise<Emulator> => {
    try {
      const { data } = await http.post<ApiItemResponse<Emulator>>(`/emulators/${id}/camera`, {
        source,
      });
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  listWebcams: async (id: string): Promise<Webcam[]> => {
    try {
      const { data } = await http.get<{ data: Array<Record<string, string>> }>(
        `/emulators/${id}/webcams`
      );
      return (data.data ?? []).map((w) => ({
        name: w.Name ?? w.name ?? "webcam0",
        description: w.Description ?? w.description ?? "",
      }));
    } catch (e) {
      handleAxiosError(e);
    }
  },
};

// ─── APKs ─────────────────────────────────────────────────────────────────

export const apksApi = {
  list: async (): Promise<APK[]> => {
    try {
      const { data } = await http.get<ApiListResponse<APK>>("/apks");
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  getById: async (id: string): Promise<APK> => {
    try {
      const { data } = await http.get<ApiItemResponse<APK>>(`/apks/${id}`);
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  upload: async (file: File, onProgress?: (pct: number) => void): Promise<APK> => {
    try {
      const form = new FormData();
      form.append("file", file);
      const { data } = await http.post<ApiItemResponse<APK>>("/apks/upload", form, {
        headers: { "Content-Type": "multipart/form-data" },
        onUploadProgress: (e) => {
          if (onProgress && e.total) {
            onProgress(Math.round((e.loaded / e.total) * 100));
          }
        },
      });
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  install: async (apkId: string, emulatorId: string): Promise<void> => {
    try {
      await http.post(`/apks/${apkId}/install`, { emulator_id: emulatorId });
    } catch (e) {
      handleAxiosError(e);
    }
  },

  uninstall: async (apkId: string, emulatorId: string): Promise<void> => {
    try {
      await http.post(`/apks/${apkId}/uninstall`, { emulator_id: emulatorId });
    } catch (e) {
      handleAxiosError(e);
    }
  },

  delete: async (id: string): Promise<void> => {
    try {
      await http.delete(`/apks/${id}`);
    } catch (e) {
      handleAxiosError(e);
    }
  },
};

// ─── Screenshots ──────────────────────────────────────────────────────────

export const screenshotsApi = {
  capture: async (emulatorId: string): Promise<Screenshot> => {
    try {
      const { data } = await http.post<ApiItemResponse<Screenshot>>(
        `/emulators/${emulatorId}/screenshots`
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  list: async (emulatorId: string): Promise<Screenshot[]> => {
    try {
      const { data } = await http.get<ApiListResponse<Screenshot>>(
        `/emulators/${emulatorId}/screenshots`
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  downloadUrl: (emulatorId: string, screenshotId: string) =>
    `/api/v1/emulators/${emulatorId}/screenshots/${screenshotId}/download`,

  delete: async (emulatorId: string, screenshotId: string): Promise<void> => {
    try {
      await http.delete(`/emulators/${emulatorId}/screenshots/${screenshotId}`);
    } catch (e) {
      handleAxiosError(e);
    }
  },
};

// ─── Recordings ───────────────────────────────────────────────────────────

export const recordingsApi = {
  start: async (emulatorId: string): Promise<Recording> => {
    try {
      const { data } = await http.post<ApiItemResponse<Recording>>(
        `/emulators/${emulatorId}/recordings/start`
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  stop: async (emulatorId: string): Promise<Recording> => {
    try {
      const { data } = await http.post<ApiItemResponse<Recording>>(
        `/emulators/${emulatorId}/recordings/stop`
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  list: async (emulatorId: string): Promise<Recording[]> => {
    try {
      const { data } = await http.get<ApiListResponse<Recording>>(
        `/emulators/${emulatorId}/recordings`
      );
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },

  downloadUrl: (emulatorId: string, recordingId: string) =>
    `/api/v1/emulators/${emulatorId}/recordings/${recordingId}/download`,

  delete: async (emulatorId: string, recordingId: string): Promise<void> => {
    try {
      await http.delete(`/emulators/${emulatorId}/recordings/${recordingId}`);
    } catch (e) {
      handleAxiosError(e);
    }
  },
};

// ─── Logcat Export ─────────────────────────────────────────────────────────

export function exportLogcatUrl(emulatorId: string) {
  return `/api/v1/emulators/${emulatorId}/logcat/export`;
}

// ─── Sessions ─────────────────────────────────────────────────────────────

export const sessionsApi = {
  list: async (emulatorId?: string): Promise<Session[]> => {
    try {
      const params = emulatorId ? { emulator_id: emulatorId } : {};
      const { data } = await http.get<ApiListResponse<Session>>("/sessions", { params });
      return data.data;
    } catch (e) {
      handleAxiosError(e);
    }
  },
};
