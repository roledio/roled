import { useEffect, useMemo, useRef, useState } from 'react';
import { useLocation, useNavigate, useParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, ArrowLeft, Eye, EyeOff, Loader2, MoreVertical, CloudUpload, Trash2 } from 'lucide-react';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { StatusBadge } from '@/components/StatusBadge';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { useAccountUserDetails } from '@/hooks/users';
import { useToast } from '@/hooks/use-toast';
import { telemetry } from '@/lib/telemetry';
import { getUsersParams } from '@/lib/paramsStore';
import {
  ACCOUNT_USER_VALIDATION,
  truncateToMaxLength,
  validateAccountUserForm,
  type AccountUserValidationResult,
} from '@/lib/validation';
import type { HttpClient } from '@/services/core/httpClient';
import { fetchProjects, fetchProjectRoles, uploadUserAvatar } from '@/services/projects';
import {
  createAccountUser,
  removeAccountUser,
  updateAccountUser,
  type AccountUserInput,
  type AssignedProject,
} from '@/services/users';

interface Props {
  httpClient: HttpClient;
}

export default function UserForm({ httpClient }: Props) {
  const { user_id } = useParams<{ user_id: string }>();
  const isNew = !user_id;
  const AUTH_BASE_URL = import.meta.env.VITE_AUTH_BASE_URL as string;
  const navigate = useNavigate();
  const location = useLocation();
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const stateAny = (location.state || {}) as { from?: string };
  const paramsFrom = getUsersParams() || stateAny?.from || '';
  const backToList = () => navigate(`/users${paramsFrom}`);

  const detailQuery = useAccountUserDetails({ httpClient, baseUrl: AUTH_BASE_URL, userId: user_id, enabled: !isNew });
  const user = detailQuery.user;

  const [displayName, setDisplayName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [isActive, setIsActive] = useState(true);

  const [avatarPreview, setAvatarPreview] = useState<string | null>(null);
  const [showUploadDialog, setShowUploadDialog] = useState(false);
  const [selectedAvatarFile, setSelectedAvatarFile] = useState<File | null>(null);
  const inputUploadRef = useRef<HTMLInputElement | null>(null);
  const [uploadingAvatar, setUploadingAvatar] = useState(false);

  const [assigned, setAssigned] = useState<AssignedProject[]>([]);
  const [showProjectDialog, setShowProjectDialog] = useState(false);
  const [projectSearch, setProjectSearch] = useState('');
  const [selectedProjectId, setSelectedProjectId] = useState('');
  const [selectedRoleId, setSelectedRoleId] = useState('');
  const [externalUserId, setExternalUserId] = useState('');

  const [showRemoveDialog, setShowRemoveDialog] = useState(false);
  const [confirmName, setConfirmName] = useState('');

  // touched state
  const [displayNameTouched, setDisplayNameTouched] = useState(false);
  const [emailTouched, setEmailTouched] = useState(false);
  const [passwordTouched, setPasswordTouched] = useState(false);

  useEffect(() => {
    if (user) {
      setDisplayName(user.display_name ?? '');
      setEmail(user.email ?? '');
      setIsActive(user.is_active);
      setAvatarPreview(user.avatar_url ?? null);
      setAssigned(
        (user.projects ?? []).map((p) => ({
          project_id: p.project_id,
          project_name: p.project_name,
          project_logo_url: p.project_logo_url ?? null,
          role_id: p.role_id,
          role_name: p.role_name,
          external_user_id: p.external_user_id ?? null,
          is_active: p.is_active,
        })),
      );
      setDisplayNameTouched(false);
      setEmailTouched(false);
      setPasswordTouched(false);
    }
  }, [user]);

  const validation = useMemo<AccountUserValidationResult>(
    () => validateAccountUserForm(displayName, email, password, !isNew),
    [displayName, email, password, isNew],
  );

  const projectsQuery = useQuery({
    queryKey: ['projects', 'user-assignment', projectSearch],
    queryFn: () => fetchProjects(httpClient, AUTH_BASE_URL, { search: projectSearch || undefined, page_size: 50, page_num: 1, sort_by: 'name', sort_dir: 'asc' }),
    enabled: showProjectDialog,
  });

  const rolesQuery = useQuery({
    queryKey: ['project-roles', selectedProjectId],
    queryFn: () => fetchProjectRoles(httpClient, AUTH_BASE_URL, selectedProjectId, 1, 100, 'name', 'asc'),
    enabled: !!selectedProjectId,
  });

  const saveMutation = useMutation({
    mutationFn: (payload: AccountUserInput) =>
      isNew ? createAccountUser(httpClient, AUTH_BASE_URL, payload) : updateAccountUser(httpClient, AUTH_BASE_URL, user_id!, payload),
    onSuccess: async (saved) => {
      telemetry.trackEvent(isNew ? 'account_user_created' : 'account_user_updated', { user_id: saved?.id ?? user_id });
      await queryClient.invalidateQueries({ queryKey: ['account-users'] });
      await queryClient.invalidateQueries({ queryKey: ['account-user', user_id] });
      toast({ title: isNew ? 'User created' : 'User saved', description: isNew ? 'New user has been added' : 'User has been updated', variant: 'default' });
      backToList();
    },
    onError: (err: Error) => {
      toast({ title: 'Save failed', description: err.message, variant: 'destructive' });
    },
  });

  const removeMutation = useMutation({
    mutationFn: () => removeAccountUser(httpClient, AUTH_BASE_URL, user_id!),
    onSuccess: async () => {
      telemetry.trackEvent('account_user_deleted', { user_id });
      await queryClient.invalidateQueries({ queryKey: ['account-users'] });
      toast({ title: 'User removed', description: 'The user was successfully removed.', variant: 'default' });
      backToList();
    },
    onError: (err: Error) => {
      toast({ title: 'Remove failed', description: err.message, variant: 'destructive' });
    },
  });

  const onAvatarFile = async (f: File | null) => {
    if (!f) return;
    try {
      setUploadingAvatar(true);
      const res = await uploadUserAvatar(httpClient, AUTH_BASE_URL, f);
      setAvatarPreview(res.url);
      toast({ title: 'Upload successful', description: 'Avatar uploaded', variant: 'default' });
    } catch (err) {
      toast({ title: 'Upload failed', description: err instanceof Error ? err.message : 'Unable to upload avatar', variant: 'destructive' });
    } finally {
      setUploadingAvatar(false);
    }
  };

  const doUploadSelectedAvatar = async () => {
    if (!selectedAvatarFile) return;
    await onAvatarFile(selectedAvatarFile);
    setShowUploadDialog(false);
    setSelectedAvatarFile(null);
  };

  const handleSave = () => {
    setDisplayNameTouched(true);
    setEmailTouched(true);
    setPasswordTouched(true);
    if (!validation.isValid) return;
    const payload: AccountUserInput = {
      display_name: displayName.trim(),
      email: email.trim(),
      password: password || undefined,
      avatar_url: avatarPreview || undefined,
      is_active: isActive,
      projects: assigned.map((p) => ({
        project_id: p.project_id,
        role_id: p.role_id,
        external_user_id: p.external_user_id || undefined,
      })),
    };
    saveMutation.mutate(payload);
  };

  const addProject = () => {
    const project = projectsQuery.data?.data.find((p) => p.id === selectedProjectId);
    const role = rolesQuery.data?.data.find((r) => r.id === selectedRoleId);
    if (!project || !role) return;
    setAssigned((prev) => [
      ...prev,
      {
        project_id: project.id,
        project_name: project.name,
        project_logo_url: project.logo_url ?? null,
        role_id: role.id,
        role_name: role.name,
        external_user_id: externalUserId.trim() || null,
        is_active: true,
      },
    ]);
    setShowProjectDialog(false);
    setSelectedProjectId('');
    setSelectedRoleId('');
    setExternalUserId('');
    setProjectSearch('');
  };

  if (!isNew && detailQuery.isLoading) {
    return (
      <div className="flex items-center justify-center py-20" data-testid="account-user-loading">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        <span className="ml-2 text-sm text-muted-foreground">Loading…</span>
      </div>
    );
  }

  if (!isNew && detailQuery.isError) {
    return (
      <div className="flex flex-col items-center justify-center py-20 space-y-2" data-testid="account-user-error">
        <AlertCircle className="h-8 w-8 text-destructive" />
        <p className="text-sm text-destructive font-medium">Failed to load user</p>
        <p className="text-xs text-muted-foreground">{detailQuery.error?.message ?? 'User data is unavailable'}</p>
      </div>
    );
  }

  const saving = saveMutation.isPending;
  const headerAvatar = avatarPreview || user?.avatar_url || null;
  const headerName = isNew ? 'Add New User' : displayName || user?.display_name || 'User';

  return (
    <div className="space-y-6 max-w-4xl">
      <div>
        <Button variant="secondary" size="sm" onClick={backToList} className="px-3">
          <ArrowLeft className="h-4 w-4 mr-2" />
          Back to Users
        </Button>
      </div>

      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          {headerAvatar ? (
            <img src={headerAvatar} alt={headerName} className="h-12 w-12 rounded object-cover border border-border" />
          ) : (
            <div className="h-12 w-12 rounded bg-muted flex items-center justify-center text-sm font-bold text-muted-foreground">
              {(headerName || 'U').charAt(0).toUpperCase()}
            </div>
          )}
          <div>
            <h1 className="text-lg font-medium">{isNew ? 'Add New User' : headerName}</h1>
            <div className="text-sm text-muted-foreground">
              {isNew ? 'Create a new account user and assign project access' : user?.email}
            </div>
          </div>
        </div>
      </div>

      {/* User Information */}
      <div className="border rounded p-4 bg-card w-full">
        <h3 className="text-lg font-medium">User Information</h3>
        <div className="text-sm text-muted-foreground">
          {isNew ? 'Set the basic information for the new user' : 'View or edit the user information'}
        </div>
        <div className="grid grid-cols-12 gap-4 mt-4">
          <div className="col-span-4 flex items-center"><Label>Avatar</Label></div>
          <div className="col-span-8 flex items-center justify-start gap-3">
            <div className="relative">
              {avatarPreview ? (
                <img src={avatarPreview} alt={displayName || 'Avatar'} className="h-20 w-20 rounded object-cover" />
              ) : (
                <div className="h-20 w-20 rounded bg-muted flex items-center justify-center text-lg font-bold text-muted-foreground">
                  {(displayName || user?.display_name || 'U').charAt(0).toUpperCase()}
                </div>
              )}
            </div>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button size="sm" variant="ghost" className="h-7 w-7 p-0" aria-label="Avatar actions">
                  <MoreVertical className="h-4 w-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={() => { setSelectedAvatarFile(null); setShowUploadDialog(true); }}>
                  <CloudUpload className="h-4 w-4 mr-2" />
                  Upload
                </DropdownMenuItem>
                <DropdownMenuItem
                  className="text-destructive focus:text-destructive"
                  onClick={() => setAvatarPreview(null)}
                  disabled={!avatarPreview}
                >
                  <Trash2 className="h-4 w-4 mr-2" />
                  Remove
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <div className="col-span-4 flex items-center">
            <Label htmlFor="user-name">Name</Label>
          </div>
          <div className="col-span-8">
            <Input
              id="user-name"
              placeholder="Enter user name"
              className={displayNameTouched && validation.errors.name ? 'border-destructive' : ''}
              value={displayName}
              onChange={(e) => {
                setDisplayName(truncateToMaxLength(e.target.value, ACCOUNT_USER_VALIDATION.name.maxLength));
                if (!displayNameTouched) setDisplayNameTouched(true);
              }}
              onBlur={() => setDisplayNameTouched(true)}
              maxLength={ACCOUNT_USER_VALIDATION.name.maxLength}
              aria-invalid={displayNameTouched && !!validation.errors.name}
            />
            {displayNameTouched && validation.errors.name && (
              <div className="text-xs text-destructive mt-1">{validation.errors.name}</div>
            )}
          </div>

          <div className="col-span-4 flex items-center">
            <Label htmlFor="user-email">Email</Label>
          </div>
          <div className="col-span-8">
            <Input
              id="user-email"
              type="email"
              placeholder="Enter email"
              className={emailTouched && validation.errors.email ? 'border-destructive' : ''}
              value={email}
              onChange={(e) => {
                setEmail(truncateToMaxLength(e.target.value, ACCOUNT_USER_VALIDATION.email.maxLength));
                if (!emailTouched) setEmailTouched(true);
              }}
              onBlur={() => setEmailTouched(true)}
              maxLength={ACCOUNT_USER_VALIDATION.email.maxLength}
              aria-invalid={emailTouched && !!validation.errors.email}
            />
            {emailTouched && validation.errors.email && (
              <div className="text-xs text-destructive mt-1">{validation.errors.email}</div>
            )}
          </div>

          <div className="col-span-4 flex items-center">
            <Label htmlFor="user-password">Password</Label>
          </div>
          <div className="col-span-8">
            <div className="relative">
              <Input
                id="user-password"
                className={`pr-10 ${passwordTouched && validation.errors.password ? 'border-destructive' : ''}`}
                type={showPassword ? 'text' : 'password'}
                value={password}
                placeholder={isNew ? 'Enter password' : 'Leave blank to keep current password'}
                onChange={(e) => {
                  setPassword(e.target.value);
                  if (!passwordTouched) setPasswordTouched(true);
                }}
                onBlur={() => setPasswordTouched(true)}
                aria-invalid={passwordTouched && !!validation.errors.password}
              />
              <button
                aria-label={showPassword ? 'Hide password' : 'Show password'}
                onClick={() => setShowPassword((s) => !s)}
                className="absolute right-2 top-1/2 -translate-y-1/2 p-1 rounded text-sm text-muted-foreground hover:bg-muted/5"
                type="button"
              >
                {showPassword ? <Eye className="h-4 w-4" /> : <EyeOff className="h-4 w-4" />}
              </button>
            </div>
            {passwordTouched && validation.errors.password && (
              <div className="text-xs text-destructive mt-1">{validation.errors.password}</div>
            )}
          </div>

          <div className="col-span-4 flex items-center">
            <Label>Status</Label>
          </div>
          <div className="col-span-8">
            <Select value={isActive ? 'active' : 'inactive'} onValueChange={(v) => setIsActive(v === 'active')}>
              <SelectTrigger className="w-[180px]">
                <SelectValue placeholder="Select status" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="active">Active</SelectItem>
                <SelectItem value="inactive">Inactive</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="col-span-12 flex justify-end pt-4">
            <div className="flex items-center gap-2">
              {!isNew && (
                <Button size="sm" variant="destructive" onClick={() => setShowRemoveDialog(true)} disabled={removeMutation.isPending}>
                  {removeMutation.isPending ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin mr-2" />
                      Removing...
                    </>
                  ) : (
                    'Remove'
                  )}
                </Button>
              )}
              <Button size="sm" variant="outline" onClick={backToList} disabled={saving}>
                Cancel
              </Button>
              <Button size="sm" onClick={handleSave} disabled={saving || uploadingAvatar}>
                {saving ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin mr-2" />
                    {isNew ? 'Creating...' : 'Saving...'}
                  </>
                ) : isNew ? (
                  'Create'
                ) : (
                  'Save'
                )}
              </Button>
            </div>
          </div>
        </div>
      </div>

      {/* Projects */}
      <div className="border rounded p-4 bg-card w-full">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-lg font-medium">Projects</h3>
            <div className="text-sm text-muted-foreground">Manage the projects this user can access and their roles</div>
          </div>
          <Button
            size="sm"
            onClick={() => {
              setSelectedProjectId('');
              setSelectedRoleId('');
              setExternalUserId('');
              setProjectSearch('');
              setShowProjectDialog(true);
            }}
          >
            Add to Project
          </Button>
        </div>

        <div className="mt-4 border rounded bg-card shadow-sm overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b bg-muted/40">
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">Project</th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">Role</th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">External User ID</th>
                  <th className="text-left font-medium text-muted-foreground px-4 py-2.5">Status</th>
                  <th className="w-10 px-4 py-2.5"> </th>
                </tr>
              </thead>
              <tbody>
                {assigned.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-3 text-sm text-muted-foreground">No projects assigned</td>
                  </tr>
                ) : (
                  assigned.map((p) => (
                    <tr key={p.project_id} className="border-b last:border-0 hover:bg-muted/20 transition-colors">
                      <td className="px-4 py-3 font-medium">
                        <div className="flex items-center gap-2">
                          {p.project_logo_url ? (
                            <img src={p.project_logo_url} alt={p.project_name} className="h-6 w-6 rounded object-cover shrink-0" />
                          ) : (
                            <div className="h-6 w-6 rounded bg-muted flex items-center justify-center text-[10px] font-bold text-muted-foreground shrink-0">
                              {(p.project_name ?? '').charAt(0).toUpperCase()}
                            </div>
                          )}
                          <span className="truncate">{p.project_name}</span>
                        </div>
                      </td>
                      <td className="px-4 py-3">
                        {p.role_name ? (
                          <Badge variant="secondary" className="text-xs">{p.role_name}</Badge>
                        ) : (
                          <span className="text-xs text-muted-foreground">—</span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-xs text-muted-foreground">{p.external_user_id || '—'}</td>
                      <td className="px-4 py-3">
                        <StatusBadge active={p.is_active} />
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex items-center justify-end">
                          <Button
                            size="sm"
                            variant="ghost"
                            className="h-7 w-7 p-0 text-destructive"
                            aria-label={`Remove ${p.project_name}`}
                            onClick={() => setAssigned((prev) => prev.filter((x) => x.project_id !== p.project_id))}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {/* Upload Avatar dialog */}
      <ConfirmDialog
        open={showUploadDialog}
        onOpenChange={(open) => { if (!open) { setShowUploadDialog(false); setSelectedAvatarFile(null); } }}
        closeOnConfirm={false}
        title="Upload Avatar"
        description="Select an image file to use as the user's avatar."
        confirmLabel="Upload"
        onConfirm={doUploadSelectedAvatar}
        disabled={!selectedAvatarFile || uploadingAvatar}
      >
        <div className="py-4">
          {uploadingAvatar ? (
            <div className="flex items-center gap-3 justify-center py-6">
              <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
              <div className="text-sm">Uploading...</div>
            </div>
          ) : (
            <div
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => { e.preventDefault(); const f = e.dataTransfer?.files?.[0]; if (f) setSelectedAvatarFile(f); }}
              className="border-2 border-dashed rounded p-6 text-center"
            >
              {selectedAvatarFile ? (
                <div className="space-y-2">
                  <div className="font-medium">{selectedAvatarFile.name}</div>
                  <div className="text-sm text-muted-foreground">{Math.round(selectedAvatarFile.size / 1024)} KB</div>
                </div>
              ) : (
                <div className="text-sm text-muted-foreground">Drag & drop an image here, or click to select</div>
              )}
              <input
                id="avatar-upload-input"
                ref={inputUploadRef}
                type="file"
                accept="image/*"
                className="hidden"
                onChange={(e) => setSelectedAvatarFile(e.target.files?.[0] ?? null)}
              />
              <div className="block mt-3">
                <Button size="sm" onClick={() => inputUploadRef.current?.click()}>Select File</Button>
              </div>
              <div className="mt-3 text-xs text-muted-foreground">Accepted formats: JPG, PNG, GIF</div>
            </div>
          )}
        </div>
      </ConfirmDialog>

      {/* Add to Project dialog */}
      <Dialog open={showProjectDialog} onOpenChange={setShowProjectDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Add to Project</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <Label>Project</Label>
              <Input
                placeholder="Search projects…"
                value={projectSearch}
                onChange={(e) => { setProjectSearch(e.target.value); setSelectedProjectId(''); setSelectedRoleId(''); }}
              />
              <Select
                value={selectedProjectId}
                onValueChange={(v) => { setSelectedProjectId(v); setSelectedRoleId(''); }}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Select a project" />
                </SelectTrigger>
                <SelectContent>
                  {(projectsQuery.data?.data ?? [])
                    .filter((p) => !assigned.some((a) => a.project_id === p.id))
                    .map((p) => (
                      <SelectItem key={p.id} value={p.id}>{p.name}</SelectItem>
                    ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>Role</Label>
              <Select value={selectedRoleId} onValueChange={setSelectedRoleId} disabled={!selectedProjectId}>
                <SelectTrigger>
                  <SelectValue placeholder="Select a role" />
                </SelectTrigger>
                <SelectContent>
                  {(rolesQuery.data?.data ?? []).map((r) => (
                    <SelectItem key={r.id} value={r.id}>{r.name}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="external-user-id">External User ID</Label>
              <Input
                id="external-user-id"
                placeholder="Optional"
                value={externalUserId}
                onChange={(e) => setExternalUserId(e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowProjectDialog(false)}>Cancel</Button>
            <Button onClick={addProject} disabled={!selectedProjectId || !selectedRoleId}>
              Add
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Remove user dialog (edit mode) */}
      <ConfirmDialog
        open={showRemoveDialog}
        onOpenChange={(open) => !open && (setConfirmName(''), setShowRemoveDialog(false))}
        title="Remove User"
        description={
          <span>
            Are you sure you want to remove <span className="font-medium">{user?.display_name}</span>?
            This action cannot be undone.
          </span>
        }
        confirmLabel={removeMutation.isPending ? 'Removing...' : 'Remove'}
        destructive
        disabled={
          removeMutation.isPending ||
          !(user && confirmName.trim().toLowerCase() === (user.display_name || '').trim().toLowerCase())
        }
        onConfirm={() => {
          if (!user) return;
          removeMutation.mutate();
        }}
      >
        <div className="mt-2">
          <p className="mb-2 text-sm text-muted-foreground">
            Please type "<span className="font-medium">{user?.display_name}</span>" to confirm removal
          </p>
          <Input
            aria-label="confirm-user-name"
            placeholder="User name"
            value={confirmName}
            onChange={(e) => setConfirmName(e.target.value)}
          />
        </div>
      </ConfirmDialog>
    </div>
  );
}
