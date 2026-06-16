import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { devicesApi } from "@/lib/api";
import { EMULATORS_KEY } from "@/hooks/use-emulators";
import type { LaunchDeviceInput } from "@/types";

export const DEVICES_KEY = ["devices"] as const;

export function useDevices() {
  return useQuery({
    queryKey: DEVICES_KEY,
    queryFn: devicesApi.list,
    staleTime: 30_000,
  });
}

export function useDevice(id: string) {
  return useQuery({
    queryKey: [...DEVICES_KEY, id],
    queryFn: () => devicesApi.getById(id),
    enabled: !!id,
  });
}

export function useLaunchDevice() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: LaunchDeviceInput }) =>
      devicesApi.launch(id, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: EMULATORS_KEY }),
  });
}
