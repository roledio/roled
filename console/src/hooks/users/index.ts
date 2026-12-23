import { useQuery } from '@tanstack/react-query';
import type { HttpClient } from '@/services/core/httpClient';
import {
  fetchAccountUser,
  fetchAccountUsers,
  fetchCurrentUser,
  type AccountUser,
  type AccountUserListParams,
  type CurrentUser,
} from '@/services/users';

type Options = { httpClient: HttpClient; baseUrl: string; enabled?: boolean };

export function useCurrentUser({ httpClient, baseUrl, enabled = true }: Options) {
  const query = useQuery<CurrentUser, Error>({
    queryKey: ['user', 'current'],
    queryFn: () => fetchCurrentUser(httpClient, baseUrl),
    retry: 1,
    enabled,
    staleTime: 5 * 60 * 1000,
  });

  return { user: query.data ?? null, isLoading: query.isLoading, error: query.error } as const;
}

type AccountUsersOptions = Options & AccountUserListParams;

export function useAccountUsers({ httpClient, baseUrl, enabled = true, ...params }: AccountUsersOptions) {
  const query = useQuery({
    queryKey: ['account-users', params],
    queryFn: () => fetchAccountUsers(httpClient, baseUrl, params),
    enabled,
    placeholderData: (previousData) => previousData,
  });

  return { users: query.data?.data ?? [], pagination: query.data?.pagination, isLoading: query.isLoading, isFetching: query.isFetching, isError: query.isError, error: query.error } as const;
}

export function useAccountUserDetails({ httpClient, baseUrl, userId, enabled = true }: Options & { userId?: string }) {
  const query = useQuery<AccountUser, Error>({
    queryKey: ['account-user', userId],
    queryFn: () => fetchAccountUser(httpClient, baseUrl, userId!),
    enabled: enabled && !!userId,
    retry: 1,
  });

  return { user: query.data ?? null, isLoading: query.isLoading, isError: query.isError, error: query.error } as const;
}
