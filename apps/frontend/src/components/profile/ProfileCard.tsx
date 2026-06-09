"use client";

import { Smartphone, Cpu, MemoryStick, HardDrive, Trash2, Lock } from "lucide-react";
import { toast } from "sonner";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDeleteProfile } from "@/hooks/use-profiles";
import type { DeviceProfile } from "@/types";

interface Props {
  profile: DeviceProfile;
  onSelect?: (profile: DeviceProfile) => void;
}

export function ProfileCard({ profile, onSelect }: Props) {
  const { mutate: deleteProfile, isPending } = useDeleteProfile();

  const handleDelete = () => {
    deleteProfile(profile.id, {
      onSuccess: () => toast.success(`Deleted "${profile.name}"`),
      onError: (e) => toast.error((e as Error).message),
    });
  };

  return (
    <Card className="group flex flex-col hover:border-primary/40 transition-colors">
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10">
              <Smartphone className="h-4 w-4 text-primary" />
            </div>
            <div className="min-w-0">
              <CardTitle className="truncate text-sm">{profile.name}</CardTitle>
              <p className="text-xs text-muted-foreground mt-0.5">{profile.manufacturer}</p>
            </div>
          </div>
          <div className="flex items-center gap-1 shrink-0">
            {profile.is_default && (
              <Badge variant="secondary" className="text-[10px] px-1.5 py-0">
                <Lock className="h-2.5 w-2.5 mr-0.5" />
                Default
              </Badge>
            )}
            <Badge variant="outline" className="text-[10px] px-1.5 py-0 font-mono">
              API {profile.api_level}
            </Badge>
          </div>
        </div>
      </CardHeader>

      <CardContent className="pb-3 flex-1">
        <div className="grid grid-cols-2 gap-x-4 gap-y-2">
          <Spec
            icon={<Cpu className="h-3 w-3" />}
            label="CPU"
            value={`${profile.cpu_cores} cores`}
          />
          <Spec
            icon={<MemoryStick className="h-3 w-3" />}
            label="RAM"
            value={`${profile.ram / 1024} GB`}
          />
          <Spec
            icon={<HardDrive className="h-3 w-3" />}
            label="Storage"
            value={`${profile.storage} GB`}
          />
          <Spec
            icon={<Smartphone className="h-3 w-3" />}
            label="Display"
            value={`${profile.resolution_width}×${profile.resolution_height}`}
          />
        </div>

        <div className="mt-3 flex items-center gap-2">
          <div className="flex items-center gap-1.5 rounded-md bg-muted px-2 py-1">
            <span className="text-[10px] font-medium text-muted-foreground">
              Android {profile.android_version}
            </span>
          </div>
          <div className="flex items-center gap-1.5 rounded-md bg-muted px-2 py-1">
            <span className="text-[10px] font-medium text-muted-foreground">
              {profile.density} DPI
            </span>
          </div>
          {profile.has_notch && (
            <div className="flex items-center gap-1.5 rounded-md bg-muted px-2 py-1">
              <span className="text-[10px] font-medium text-muted-foreground capitalize">
                {profile.notch_type || "Notch"}
              </span>
            </div>
          )}
        </div>
      </CardContent>

      <CardFooter className="pt-0 gap-2">
        {onSelect && (
          <Button
            size="sm"
            className="flex-1"
            onClick={() => onSelect(profile)}
          >
            Use Profile
          </Button>
        )}
        {!profile.is_default && (
          <Button
            size="sm"
            variant="ghost"
            className="text-destructive hover:text-destructive hover:bg-destructive/10"
            onClick={handleDelete}
            loading={isPending}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        )}
      </CardFooter>
    </Card>
  );
}

function Spec({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center gap-1.5">
      <span className="text-muted-foreground">{icon}</span>
      <span className="text-xs text-muted-foreground">{label}:</span>
      <span className="text-xs font-medium">{value}</span>
    </div>
  );
}
