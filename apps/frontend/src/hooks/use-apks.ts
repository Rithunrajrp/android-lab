import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apksApi } from "@/lib/api";

export const APKS_KEY = ["apks"] as const;

export function useAPKs() {
  return useQuery({
    queryKey: APKS_KEY,
    queryFn: apksApi.list,
    staleTime: 30_000,
  });
}

export function useUploadAPK() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      file,
      onProgress,
    }: {
      file: File;
      onProgress?: (pct: number) => void;
    }) => apksApi.upload(file, onProgress),
    onSuccess: () => qc.invalidateQueries({ queryKey: APKS_KEY }),
  });
}

export function useInstallAPK() {
  return useMutation({
    mutationFn: ({ apkId, emulatorId }: { apkId: string; emulatorId: string }) =>
      apksApi.install(apkId, emulatorId),
  });
}

export function useDeleteAPK() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apksApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: APKS_KEY }),
  });
}
