import request from '../utils/request'
import type { Asset } from '../types/asset'

export type TeamRole = 'owner' | 'admin' | 'member' | 'viewer'

export interface TeamUser {
  id: number
  email: string
  display_name?: string
  avatar_url?: string
}

export interface Team {
  id: number
  name: string
  avatar_url?: string
  owner_id: number
  owner?: TeamUser
  created_at: string
  updated_at: string
}

export interface TeamMember {
  id: number
  team_id: number
  user_id: number
  role: TeamRole
  team?: Team
  user?: TeamUser
  created_at: string
  updated_at: string
}

export interface TeamInvite {
  id: number
  team_id: number
  code: string
  role: TeamRole
  status: 'active' | 'used' | 'revoked'
  expires_at: string
  created_at: string
}

export interface TeamUsageSummary {
  today_calls: number
  today_tokens: number
  month_tokens: number
  month_credits: number
  asset_count: number
}

export interface TeamMemberAnalytics {
  member: TeamMember
  today_calls: number
  month_calls: number
  month_tokens: number
  month_credits: number
  asset_count: number
  recent_model?: string
  last_active_at?: string
  model_usage?: TeamModelUsage[]
}

export interface TeamModelUsage {
  service_type: string
  model: string
  calls: number
  tokens: number
  credits: number
  token_price_per_million: number
}

export interface TeamUsageLog {
  id: string
  user_id: number
  user?: TeamUser
  resource_type: 'image' | 'video' | 'text' | string
  resource_id?: number
  provider?: string
  model?: string
  prompt?: string
  status?: string
  tokens?: number
  credits?: number
  reference_id?: string
  result_url?: string
  result_local_path?: string
  thumbnail_url?: string
  error_msg?: string
  completed_at?: string
  created_at: string
}

export interface PaginationResult<T> {
  items: T[]
  pagination: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
}

export const teamAPI = {
  listTeams() {
    return request.get<TeamMember[]>('/teams')
  },

  createTeam(data: { name: string; avatar_url?: string }) {
    return request.post<Team>('/teams', data)
  },

  getTeam(id: number) {
    return request.get<Team>(`/teams/${id}`)
  },

  listMembers(teamId: number) {
    return request.get<TeamMember[]>(`/teams/${teamId}/members`)
  },

  createInvite(teamId: number, data: { role: TeamRole; expire_days: number }) {
    return request.post<TeamInvite>(`/teams/${teamId}/invites`, data)
  },

  joinByInvite(code: string) {
    return request.post<TeamMember>('/teams/join', { code })
  },

  updateMemberRole(teamId: number, memberId: number, role: TeamRole) {
    return request.patch<TeamMember>(`/teams/${teamId}/members/${memberId}/role`, { role })
  },

  updateMemberDisplayName(teamId: number, memberId: number, display_name: string) {
    return request.patch<TeamMember>(`/teams/${teamId}/members/${memberId}/display-name`, { display_name })
  },

  removeMember(teamId: number, memberId: number) {
    return request.delete(`/teams/${teamId}/members/${memberId}`)
  },

  getAnalyticsSummary(teamId: number) {
    return request.get<TeamUsageSummary>(`/teams/${teamId}/analytics/summary`)
  },

  getMemberAnalytics(teamId: number) {
    return request.get<TeamMemberAnalytics[]>(`/teams/${teamId}/analytics/members`)
  },

  listUsageLogs(teamId: number, params?: { member_id?: number; service_type?: string; page?: number; page_size?: number }) {
    return request.get<PaginationResult<TeamUsageLog>>(`/teams/${teamId}/usage-logs`, { params })
  },

  listMemberAssets(teamId: number, memberId: number, params?: { type?: string; page?: number; page_size?: number }) {
    return request.get<PaginationResult<Asset>>(`/teams/${teamId}/members/${memberId}/assets`, { params })
  }
}
