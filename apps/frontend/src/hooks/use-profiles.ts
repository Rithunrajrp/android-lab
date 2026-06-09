import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { profilesApi } from "@/lib/api";
import type { CreateProfileInput } from "@/types";

export const PROFILES_KEY = ["profiles"] as const;

export function useProfiles() {
  return useQuery({
    queryKey: PROFILES_KEY,
    queryFn: profilesApi.list,
    staleTime: 30_000,
  });
}

export function useProfile(id: string) {
  return useQuery({
    queryKey: [...PROFILES_KEY, id],
    queryFn: () => profilesApi.getById(id),
    enabled: !!id,
  });
}

export function useCreateProfile() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateProfileInput) => profilesApi.create(input),
    onSuccess: () => qc.invalidateQueries({ queryKey: PROFILES_KEY }),
  });
}

export function useUpdateProfile(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateProfileInput) => profilesApi.update(id, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: PROFILES_KEY }),
  });
}

export function useDeleteProfile() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => profilesApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: PROFILES_KEY }),
  });
}
