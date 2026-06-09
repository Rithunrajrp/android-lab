import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { emulatorsApi } from "@/lib/api";
import type { CreateEmulatorInput } from "@/types";

export const EMULATORS_KEY = ["emulators"] as const;

export function useEmulators() {
  return useQuery({
    queryKey: EMULATORS_KEY,
    queryFn: emulatorsApi.list,
    refetchInterval: 5000, // Poll every 5s to catch status changes
    staleTime: 2000,
  });
}

export function useEmulator(id: string) {
  return useQuery({
    queryKey: [...EMULATORS_KEY, id],
    queryFn: () => emulatorsApi.getById(id),
    enabled: !!id,
    refetchInterval: 3000,
  });
}

export function useEmulatorMetrics(id: string, enabled: boolean) {
  return useQuery({
    queryKey: [...EMULATORS_KEY, id, "metrics"],
    queryFn: () => emulatorsApi.getMetrics(id),
    enabled: enabled && !!id,
    refetchInterval: 5000,
  });
}

export function useCreateEmulator() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateEmulatorInput) => emulatorsApi.create(input),
    onSuccess: () => qc.invalidateQueries({ queryKey: EMULATORS_KEY }),
  });
}

export function useStartEmulator() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, noWindow }: { id: string; noWindow?: boolean }) =>
      emulatorsApi.start(id, noWindow),
    onSuccess: () => qc.invalidateQueries({ queryKey: EMULATORS_KEY }),
  });
}

export function useStopEmulator() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => emulatorsApi.stop(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: EMULATORS_KEY }),
  });
}

export function useDeleteEmulator() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => emulatorsApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: EMULATORS_KEY }),
  });
}
