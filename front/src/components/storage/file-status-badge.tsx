import { Badge } from '@/components/ui/badge';
import type { FileStatus } from '@/types/storage';

interface FileStatusBadgeProps {
  status: FileStatus;
}

const statusConfig: Record<
  FileStatus,
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  uploading:   { label: 'Uploading',   variant: 'secondary'    },
  uploaded:    { label: 'Uploaded',    variant: 'secondary'    },
  processing:  { label: 'Processing', variant: 'secondary'    },
  available:   { label: 'Available',   variant: 'default'      },
  failed:      { label: 'Failed',      variant: 'destructive'  },
  deleted:     { label: 'Deleted',     variant: 'destructive'  },
  quarantined: { label: 'Quarantined', variant: 'destructive'  },
};

export function FileStatusBadge({ status }: FileStatusBadgeProps) {
  const { label, variant } = statusConfig[status] ?? { label: status, variant: 'outline' };
  return <Badge variant={variant}>{label}</Badge>;
}
