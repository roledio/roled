import type { LucideIcon } from 'lucide-react';
import { Card, CardContent } from '@/components/ui/card';

interface StatCardProps {
  icon: LucideIcon;
  label: string;
  value: string | number;
  hint?: string;
}

export function StatCard({ icon: Icon, label, value, hint }: StatCardProps) {
  return (
    <Card>
      <CardContent className="p-4 flex items-center gap-4">
        <div className="h-10 w-10 rounded bg-muted flex items-center justify-center shrink-0">
          <Icon className="h-5 w-5 text-muted-foreground" />
        </div>
        <div className="min-w-0">
          <div className="text-sm text-muted-foreground truncate">{label}</div>
          <div className="text-xl font-semibold leading-tight">{value}</div>
          {hint ? <div className="text-xs text-muted-foreground truncate">{hint}</div> : null}
        </div>
      </CardContent>
    </Card>
  );
}
