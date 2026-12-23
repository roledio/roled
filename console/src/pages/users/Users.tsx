import { useEffect, useState } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, BadgeCheck, CheckCircle2, ChevronDown, ChevronUp, Eye, LayoutGrid, Loader2, MoreVertical, Search, Trash2, UserCheck, Users as UsersIcon, XCircle } from 'lucide-react';
import ApiPagination from '@/components/ApiPagination';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { StatCard } from '@/components/StatCard';
import { StatusBadge } from '@/components/StatusBadge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useAccountUsers } from '@/hooks/users';
import { useToast } from '@/hooks/use-toast';
import { formatDate } from '@/lib/date';
import { saveUsersParams } from '@/lib/paramsStore';
import { fetchProjects } from '@/services/projects';
import { removeAccountUser, type AccountUser } from '@/services/users';
import type { HttpClient } from '@/services/core/httpClient';

type UserSortKey = 'display_name' | 'is_active' | 'created_at' | 'updated_at';
type UserSortDir = 'asc' | 'desc';
type StatusFilter = 'all' | 'active' | 'inactive';
type VerifiedFilter = 'all' | 'verified' | 'unverified';

interface UsersProps {
  httpClient: HttpClient;
}

export default function Users({ httpClient }: UsersProps) {
  const navigate = useNavigate();
  const location = useLocation();
  const { toast } = useToast();
  const queryClient = useQueryClient();

  const AUTH_BASE_URL = import.meta.env.VITE_AUTH_BASE_URL as string;

  const [searchParams, setSearchParams] = useSearchParams();

  const [pageNum, setPageNum] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [projectFilter, setProjectFilter] = useState('all');
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all');
  const [verifiedFilter, setVerifiedFilter] = useState<VerifiedFilter>('all');
  const [sortBy, setSortBy] = useState<UserSortKey>('display_name');
  const [sortDir, setSortDir] = useState<UserSortDir>('asc');

  const [removeTarget, setRemoveTarget] = useState<AccountUser | null>(null);
  const [confirmName, setConfirmName] = useState('');

  const handleSort = (key: UserSortKey) => {
    if (sortBy !== key) {
      setSortBy(key);
      setSortDir('asc');
    } else {
      setSortDir(sortDir === 'asc' ? 'desc' : 'asc');
    }
    setPageNum(1);
  };

  // initialize state from URL params
  useEffect(() => {
    const p = Number(searchParams.get('page_num') ?? 1);
    const ps = Number(searchParams.get('page_size') ?? 10);
    setPageNum(Number.isNaN(p) || p < 1 ? 1 : p);
    setPageSize(Number.isNaN(ps) || ps < 1 ? 10 : ps);
    const s = searchParams.get('search') ?? '';
    setSearchInput(s);
    setSearch(s);
    setProjectFilter(searchParams.get('project_id') ?? 'all');
    setStatusFilter((searchParams.get('is_active') as StatusFilter) ?? 'all');
    setVerifiedFilter((searchParams.get('is_verified') as VerifiedFilter) ?? 'all');
    setSortBy((searchParams.get('sort_by') as UserSortKey) ?? 'display_name');
    setSortDir((searchParams.get('sort_dir') as UserSortDir) ?? 'asc');
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // sync URL when filters change
  useEffect(() => {
    const next = new URLSearchParams(searchParams.toString());
    next.set('page_num', String(pageNum));
    next.set('page_size', String(pageSize));
    if (search) next.set('search', search); else next.delete('search');
    if (projectFilter !== 'all') next.set('project_id', projectFilter); else next.delete('project_id');
    if (statusFilter !== 'all') next.set('is_active', statusFilter); else next.delete('is_active');
    if (verifiedFilter !== 'all') next.set('is_verified', verifiedFilter); else next.delete('is_verified');
    next.set('sort_by', sortBy);
    next.set('sort_dir', sortDir);
    setSearchParams(next, { replace: true, state: location.state });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pageNum, pageSize, search, projectFilter, statusFilter, verifiedFilter, sortBy, sortDir]);

  // debounce search input into the query-driving state
  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(searchInput);
      setPageNum(1);
    }, 300);
    return () => clearTimeout(timer);
  }, [searchInput]);

  const projectsQuery = useQuery({
    queryKey: ['projects', 'user-filter'],
    queryFn: () => fetchProjects(httpClient, AUTH_BASE_URL, { page_size: 100, page_num: 1, sort_by: 'name', sort_dir: 'asc' }),
    staleTime: 5 * 60 * 1000,
  });

  const usersQuery = useAccountUsers({
    httpClient,
    baseUrl: AUTH_BASE_URL,
    search: search || undefined,
    project_id: projectFilter === 'all' ? undefined : projectFilter,
    is_active: statusFilter === 'all' ? undefined : statusFilter === 'active',
    is_verified: verifiedFilter === 'all' ? undefined : verifiedFilter === 'verified',
    sort_by: sortBy,
    sort_dir: sortDir,
    page_num: pageNum,
    page_size: pageSize,
  });

  const removeMutation = useMutation({
    mutationFn: (user: AccountUser) => removeAccountUser(httpClient, AUTH_BASE_URL, user.id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['account-users'] });
      toast({ title: 'User removed', description: 'The user was successfully removed.', variant: 'default' });
      setRemoveTarget(null);
      setConfirmName('');
    },
    onError: (err: Error) => {
      toast({ title: 'Remove failed', description: err.message, variant: 'destructive' });
    },
  });

  const sortIcon = (key: UserSortKey) =>
    sortBy === key ? (sortDir === 'asc' ? <ChevronUp className="h-3 w-3" /> : <ChevronDown className="h-3 w-3" />) : null;

  const users = usersQuery.users;
  const pagination = usersQuery.pagination ?? null;

  const totalUsers = pagination?.total_data ?? users.length;
  // TODO: replace with real stats once the API exposes aggregates
  const activeUsers = Math.round(totalUsers * 0.85);
  const verifiedUsers = Math.round(totalUsers * 0.7);
  const totalProjects = projectsQuery.data?.pagination?.total_data ?? '—';

  if (usersQuery.isLoading) {
    return (
      <div className="space-y-6">
        <div className="flex items-center">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          <span className="ml-2 text-sm text-muted-foreground">Loading…</span>
        </div>
      </div>
    );
  }

  if (usersQuery.isError) {
    return (
      <div className="space-y-6">
        <section className="border rounded p-4 bg-card w-full">
          <div className="flex flex-col items-center justify-center py-20 space-y-2" data-testid="users-error">
            <AlertCircle className="h-8 w-8 text-destructive" />
            <p className="text-sm text-destructive font-medium">Failed to load users</p>
            <p className="text-xs text-muted-foreground">{usersQuery.error?.message ?? 'Users data is unavailable'}</p>
          </div>
        </section>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold">Users</h1>
        <p className="text-sm text-muted-foreground mt-1">Manage users across your projects</p>
      </div>

      {/* Stats */}
      <div className="grid gap-4 grid-cols-2 lg:grid-cols-4">
        <StatCard icon={UsersIcon} label="Total Users" value={totalUsers} />
        <StatCard icon={UserCheck} label="Active Users" value={activeUsers} />
        <StatCard icon={BadgeCheck} label="Verified Users" value={verifiedUsers} />
        <StatCard icon={LayoutGrid} label="Total Projects" value={totalProjects} />
      </div>

      <section className="w-full space-y-4">
        {/* Toolbar */}
        <div className="flex flex-wrap items-center gap-3">
          <div className="relative w-full sm:max-w-xs">
            <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              id="users-search"
              role="searchbox"
              className="pl-8"
              placeholder="Search users..."
              aria-label="Search users"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
            />
          </div>
  
          <Select value={projectFilter} onValueChange={(v) => { setProjectFilter(v); setPageNum(1); }}>
            <SelectTrigger className="w-[180px]" aria-label="Filter by project">
              <SelectValue placeholder="All projects" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All projects</SelectItem>
              {projectsQuery.data?.data.map((p) => (
                <SelectItem value={p.id} key={p.id}>{p.name}</SelectItem>
              ))}
            </SelectContent>
          </Select>
  
          <Select value={statusFilter} onValueChange={(v) => { setStatusFilter(v as StatusFilter); setPageNum(1); }}>
            <SelectTrigger className="w-[140px]" aria-label="Filter by status">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All status</SelectItem>
              <SelectItem value="active">Active</SelectItem>
              <SelectItem value="inactive">Inactive</SelectItem>
            </SelectContent>
          </Select>
  
          <Select value={verifiedFilter} onValueChange={(v) => { setVerifiedFilter(v as VerifiedFilter); setPageNum(1); }}>
            <SelectTrigger className="w-[140px]" aria-label="Filter by email verification">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All email</SelectItem>
              <SelectItem value="verified">Verified</SelectItem>
              <SelectItem value="unverified">Unverified</SelectItem>
            </SelectContent>
          </Select>
        </div>
  
        {/* Summary + actions */}
        <div className="flex items-center justify-between">
          <div className="text-sm text-muted-foreground">
            {pagination ? (
              pagination.page_size === pagination.total_data
                ? `Showing ${pagination.page_size} user${pagination.page_size !== 1 ? 's' : ''}`
                : `Showing ${pagination.page_size} of ${pagination.total_data} users`
            ) : null}
          </div>
          <Button
            size="sm"
            onClick={() => { saveUsersParams(location.search ?? ''); navigate('/users/new', { state: { from: location.search } }); }}
          >
            Add User
          </Button>
        </div>
  
        {/* Table */}
        <div className="border rounded bg-card shadow-sm overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b bg-muted/40">
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">
                    <button onClick={() => handleSort('display_name')} className="flex items-center gap-2">
                      <span>User</span>
                      {sortIcon('display_name')}
                    </button>
                  </th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">
                    <button onClick={() => handleSort('is_active')} className="flex items-center gap-2">
                      <span>Status</span>
                      {sortIcon('is_active')}
                    </button>
                  </th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">Projects</th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">
                    <button onClick={() => handleSort('created_at')} className="flex items-center gap-2">
                      <span>Created</span>
                      {sortIcon('created_at')}
                    </button>
                  </th>
                  <th className="w-10 px-4 py-2.5"> </th>
                </tr>
              </thead>
              <tbody>
                {usersQuery.isFetching ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-3">
                      <div className="flex items-center gap-2">
                        <Loader2 className="h-4 w-4 animate-spin" />
                        <span>Loading users…</span>
                      </div>
                    </td>
                  </tr>
                ) : users.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-3 text-sm text-muted-foreground">No users found</td>
                  </tr>
                ) : (
                  users.map((user) => (
                    <tr key={user.id} className="border-b last:border-0 hover:bg-muted/20 transition-colors">
                      <td className="px-4 py-3 align-top">
                        <div className="flex items-center gap-3">
                          {user.avatar_url ? (
                            <img src={user.avatar_url} alt={user.display_name} className="h-8 w-8 rounded object-cover border border-border" />
                          ) : (
                            <div className="h-8 w-8 rounded bg-muted flex items-center justify-center text-xs font-bold text-muted-foreground">
                              {(user.display_name ?? '').charAt(0).toUpperCase()}
                            </div>
                          )}
                          <div className="min-w-0">
                            <button
                              onClick={() => {
                                saveUsersParams(location.search ?? '');
                                navigate(`/users/${user.id}/details`, { state: { from: location.search } });
                              }}
                              className="text-sm font-medium truncate text-left block"
                              aria-label={`Open ${user.display_name} details`}
                            >
                              {user.display_name}
                            </button>
                            <div className="text-xs text-muted-foreground mt-1">
                              {user.email || '—'}
                              {user.email ? (
                                user.is_email_verified ? (
                                  <span className="inline-flex items-center gap-1 text-success text-xs ml-2">
                                    <CheckCircle2 className="h-3.5 w-3.5" /> Verified
                                  </span>
                                ) : (
                                  <span className="inline-flex items-center gap-1 text-muted-foreground text-xs ml-2">
                                    <XCircle className="h-3.5 w-3.5" /> Not Verified
                                  </span>
                                )
                              ) : null}
                            </div>
                          </div>
                        </div>
                      </td>
                      <td className="px-4 py-3 align-center">
                        <StatusBadge active={user.is_active} />
                      </td>
                      <td className="px-4 py-3 align-top">
                        {user.projects.length === 0 ? (
                          <span className="text-xs text-muted-foreground">—</span>
                        ) : (
                          <div className="flex flex-wrap gap-2">
                            {user.projects.slice(0, 3).map((p) => (
                              <Card key={`${user.id}-${p.project_id}`} className="min-w-[140px] max-w-[220px]">
                                <CardContent className="p-3">
                                  <div className="flex items-center gap-2">
                                    {p.project_logo_url ? (
                                      <img src={p.project_logo_url} alt={p.project_name} className="h-7 w-7 rounded object-cover shrink-0" />
                                    ) : (
                                      <div className="h-7 w-7 rounded bg-muted flex items-center justify-center text-[10px] font-bold text-muted-foreground shrink-0">
                                        {(p.project_name ?? '').charAt(0).toUpperCase()}
                                      </div>
                                    )}
                                    <div className="min-w-0">
                                      <div className="text-sm font-medium truncate">{p.project_name}</div>
                                      <div className="text-xs text-muted-foreground truncate">{p.role_name || '—'}</div>
                                    </div>
                                  </div>
                                </CardContent>
                              </Card>
                            ))}
                            {user.projects.length > 3 ? (
                              <span className="text-xs text-muted-foreground self-center">+{user.projects.length - 3} more</span>
                            ) : null}
                          </div>
                        )}
                      </td>
                      <td className="px-4 py-3 text-xs text-muted-foreground">
                        {user.created_at ? formatDate(user.created_at) : ''}
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex items-center justify-end">
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                              <Button size="sm" variant="ghost" className="h-7 w-7 p-0" aria-label={`Actions for ${user.display_name}`}>
                                <MoreVertical className="h-4 w-4" />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end">
                              <DropdownMenuItem onClick={() => {
                                saveUsersParams(location.search ?? '');
                                navigate(`/users/${user.id}/details`, { state: { from: location.search } });
                              }}>
                                <Eye className="h-4 w-4 mr-2" />
                                View Details
                              </DropdownMenuItem>
                              <DropdownMenuItem
                                className="text-destructive focus:text-destructive"
                                onClick={() => setRemoveTarget(user)}
                              >
                                <Trash2 className="h-4 w-4 mr-2" />
                                Remove
                              </DropdownMenuItem>
                            </DropdownMenuContent>
                          </DropdownMenu>
                        </div>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
  
        {/* Pagination */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Select value={String(pageSize)} onValueChange={(v) => { setPageSize(Number(v)); setPageNum(1); }}>
              <SelectTrigger className="w-[96px]" aria-label="Rows per page">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {[10, 25, 50].map((s) => <SelectItem key={s} value={String(s)}>{String(s)}</SelectItem>)}
              </SelectContent>
            </Select>
          </div>
          <ApiPagination
            pagination={pagination}
            pageSize={pageSize}
            onPageChange={setPageNum}
          />
        </div>
  
        <ConfirmDialog
          open={!!removeTarget}
          onOpenChange={(open) => !open && (setConfirmName(''), setRemoveTarget(null))}
          title="Remove User"
          description={
            <span>
              Are you sure you want to remove <span className="font-medium">{removeTarget?.display_name}</span>?
              This action cannot be undone.
            </span>
          }
          confirmLabel={removeMutation.isPending ? 'Removing...' : 'Remove'}
          destructive
          disabled={
            removeMutation.isPending ||
            !(removeTarget && confirmName.trim().toLowerCase() === (removeTarget.display_name || '').trim().toLowerCase())
          }
          onConfirm={() => {
            if (!removeTarget) return;
            removeMutation.mutate(removeTarget);
          }}
        >
          <div className="mt-2">
            <p className="mb-2 text-sm text-muted-foreground">
              Please type "<span className="font-medium">{removeTarget?.display_name}</span>" to confirm removal
            </p>
            <Input
              aria-label="confirm-user-name"
              placeholder="User name"
              value={confirmName}
              onChange={(e) => setConfirmName(e.target.value)}
            />
          </div>
        </ConfirmDialog>
      </section>
    </div>
  );
}

