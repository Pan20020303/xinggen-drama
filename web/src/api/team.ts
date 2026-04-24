import request from '../utils/request'

export type TeamRole = 'owner' | 'admin' | 'member' | 'viewer'

export interface TeamUser {
  id: number
  email: string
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

  removeMember(teamId: number, memberId: number) {
    return request.delete(`/teams/${teamId}/members/${memberId}`)
  }
}
