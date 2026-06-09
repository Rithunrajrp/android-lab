import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { recordingsApi, screenshotsApi } from "@/lib/api";

export const recordingsKey = (emulatorId: string) => ["recordings", emulatorId] as const;
export const screenshotsKey = (emulatorId: string) => ["screenshots", emulatorId] as const;

export function useRecordings(emulatorId: string) {
  return useQuery({
    queryKey: recordingsKey(emulatorId),
    queryFn: () => recordingsApi.list(emulatorId),
    staleTime: 10_000,
  });
}

export function useStartRecording(emulatorId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => recordingsApi.start(emulatorId),
    onSuccess: () => qc.invalidateQueries({ queryKey: recordingsKey(emulatorId) }),
  });
}

export function useStopRecording(emulatorId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => recordingsApi.stop(emulatorId),
    onSuccess: () => qc.invalidateQueries({ queryKey: recordingsKey(emulatorId) }),
  });
}

export function useDeleteRecording(emulatorId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (recordingId: string) => recordingsApi.delete(emulatorId, recordingId),
    onSuccess: () => qc.invalidateQueries({ queryKey: recordingsKey(emulatorId) }),
  });
}

export function useScreenshots(emulatorId: string) {
  return useQuery({
    queryKey: screenshotsKey(emulatorId),
    queryFn: () => screenshotsApi.list(emulatorId),
    staleTime: 10_000,
  });
}

export function useCaptureScreenshot(emulatorId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => screenshotsApi.capture(emulatorId),
    onSuccess: () => qc.invalidateQueries({ queryKey: screenshotsKey(emulatorId) }),
  });
}

export function useDeleteScreenshot(emulatorId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (screenshotId: string) => screenshotsApi.delete(emulatorId, screenshotId),
    onSuccess: () => qc.invalidateQueries({ queryKey: screenshotsKey(emulatorId) }),
  });
}
