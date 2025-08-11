import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface User {
  id: number;
  username: string;
  gender?: string;
  age?: number;
  birth_date?: string;
  bio?: string;
  avatar_url?: string;
  created_at: string;
  updated_at: string;
}

export interface UserProfile extends User {
  post_count: number;
  poll_count: number;
  follower_count: number;
  following_count: number;
  is_following: boolean;
}

export interface AuthResponse {
  success: boolean;
  message: string;
  user?: User;
}

export interface Post {
  id: number;
  user_id: number;
  username: string;
  user_avatar_url: string;
  community_id?: number;
  community_name?: string;
  content: string;
  image_url?: string;
  original_post?: Post;
  quote_content?: string;
  like_count: number;
  retweet_count: number;
  is_liked_by_user: boolean;
  is_retweeted_by_user: boolean;
  created_at: string;
}

export interface PostListResponse {
  posts: Post[];
  total: number;
}

export interface PollOption {
  id: number;
  text: string;
  vote_count: number;
  percentage: number;
  user_voted: boolean;
}

export interface Poll {
  id: number;
  user_id: number;
  username: string;
  user_avatar?: string;
  question: string;
  image_url?: string;
  is_private: boolean;
  share_link?: string;
  options: PollOption[];
  user_voted: boolean;
  user_vote_id?: number;
  created_at: string;
}

export interface PollListResponse {
  polls: Poll[];
  total: number;
}

export interface CreatePollRequest {
  question: string;
  options: string[];
  image_url?: string;
  is_private: boolean;
}

export interface VoteRequest {
  option_id: number;
}

export interface Community {
  id: number;
  name: string;
  description: string;
  is_private: boolean;
  created_by: number;
  creator_username: string;
  member_count: number;
  post_count: number;
  is_member: boolean;
  created_at: string;
  user_role?: 'owner' | 'member' | 'moderator';
}

export interface CommunityListResponse {
  communities: Community[];
  total: number;
}

export interface CreateCommunityRequest {
  name: string;
  description: string;
  is_private: boolean;
}

export interface CommunityMember {
  id: number;
  username: string;
  avatar_url?: string;
  joined_at: string;
}

export interface Comment {
  id: number;
  user_id: number;
  username: string;
  user_avatar: string;
  content: string;
  created_at: string;
  is_owner: boolean;
}

export interface CommentListResponse {
  comments: Comment[];
  total: number;
}

export const authService = {
  register: async (username: string, birthDate: string, gender: string): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>('/auth/register', { 
      username,
      birth_date: birthDate + 'T00:00:00Z',
      gender
    });
    return response.data;
  },

  login: async (username: string): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>('/auth/login', { username });
    return response.data;
  },
};

export const postService = {
  createPost: async (content: string, username: string, imageUrl?: string, communityId?: number): Promise<Post> => {
    const response = await api.post<Post>('/posts', 
      { content, image_url: imageUrl, community_id: communityId },
      { headers: { 'X-Username': username } }
    );
    return response.data;
  },

  getPosts: async (page: number = 1, limit: number = 20, username?: string): Promise<PostListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<PostListResponse>(`/posts?page=${page}&limit=${limit}`, { headers });
    return response.data;
  },

  getUserPosts: async (username: string): Promise<PostListResponse> => {
    const response = await api.get<PostListResponse>(`/posts/user/${username}`);
    return response.data;
  },

  getCommunityPosts: async (communityId: number, username?: string): Promise<PostListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<PostListResponse>(`/communities/${communityId}/posts`, { headers });
    return response.data;
  },

  deletePost: async (postId: number, username: string): Promise<void> => {
    await api.delete(`/posts/${postId}`, { headers: { 'X-Username': username } });
  },
};

export const pollService = {
  createPoll: async (data: CreatePollRequest, username: string): Promise<Poll> => {
    const response = await api.post<Poll>('/polls', 
      data,
      { headers: { 'X-Username': username } }
    );
    return response.data;
  },

  getPolls: async (username?: string, page: number = 1, limit: number = 20): Promise<PollListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<PollListResponse>(`/polls?page=${page}&limit=${limit}`, { headers });
    return response.data;
  },

  getCommunityPolls: async (communityId: number, username?: string): Promise<PollListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<PollListResponse>(`/communities/${communityId}/polls`, { headers });
    return response.data;
  },

  votePoll: async (pollId: number, optionId: number, username: string): Promise<Poll> => {
    const response = await api.post<Poll>(`/polls/${pollId}/vote`, 
      { option_id: optionId },
      { headers: { 'X-Username': username } }
    );
    return response.data;
  },

  getPollByDemographic: async (pollId: number, gender?: string, ageMin?: number, ageMax?: number): Promise<Poll> => {
    let params = '';
    if (gender) params += `gender=${gender}&`;
    if (ageMin) params += `age_min=${ageMin}&`;
    if (ageMax) params += `age_max=${ageMax}&`;
    params = params.slice(0, -1); // Remove trailing &

    const response = await api.get<Poll>(`/polls/${pollId}/demographic${params ? '?' + params : ''}`);
    return response.data;
  },

  getPollByShareLink: async (shareLink: string, username?: string): Promise<Poll> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<Poll>(`/polls/share/${shareLink}`, { headers });
    return response.data;
  },
};

export const userService = {
  getProfile: async (username: string, currentUsername?: string): Promise<UserProfile> => {
    const headers = currentUsername ? { 'X-Username': currentUsername } : {};
    const response = await api.get<UserProfile>(`/users/${username}`, { headers });
    return response.data;
  },

  followUser: async (username: string, currentUsername: string): Promise<{ success: boolean; is_following: boolean }> => {
    const response = await api.post(`/users/${username}/follow`, {}, {
      headers: { 'X-Username': currentUsername }
    });
    return response.data;
  },

  getSettings: async (username: string): Promise<{ profile_privacy: string }> => {
    const response = await api.get('/settings', {
      headers: { 'X-Username': username }
    });
    return response.data;
  },

  updateSettings: async (username: string, settings: { profile_privacy?: string }): Promise<{ success: boolean }> => {
    const response = await api.put('/settings', settings, {
      headers: { 'X-Username': username }
    });
    return response.data;
  },
};

export const communityService = {
  createCommunity: async (name: string, description: string, isPrivate: boolean, username: string): Promise<Community> => {
    const response = await api.post<Community>('/communities', { 
      name, 
      description, 
      is_private: isPrivate 
    }, {
      headers: { 'X-Username': username }
    });
    return response.data;
  },

  getCommunities: async (username?: string, page: number = 1, limit: number = 20): Promise<CommunityListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<CommunityListResponse>(`/communities?page=${page}&limit=${limit}`, { headers });
    return response.data;
  },

  getCommunity: async (id: number, username?: string): Promise<Community> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<Community>(`/communities/${id}`, { headers });
    return response.data;
  },

  getCommunityDetail: async (id: number, username?: string): Promise<Community> => {
    return communityService.getCommunity(id, username);
  },

  joinCommunity: async (id: number, username: string): Promise<{ success: boolean; is_member: boolean }> => {
    const response = await api.post(`/communities/${id}/join`, {}, {
      headers: { 'X-Username': username }
    });
    return response.data;
  },

  leaveCommunity: async (id: number, username: string): Promise<{ success: boolean }> => {
    const response = await api.delete(`/communities/${id}/leave`, {
      headers: { 'X-Username': username }
    });
    return response.data;
  },

  getCommunityMembers: async (id: number, username?: string): Promise<CommunityMember[]> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<{ members: CommunityMember[] }>(`/communities/${id}/members`, { headers });
    return response.data.members;
  },

  getCommunityPosts: async (id: number, username?: string, page: number = 1, limit: number = 20): Promise<PostListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<PostListResponse>(`/communities/${id}/posts?page=${page}&limit=${limit}`, { headers });
    return response.data;
  },
};

export const commentService = {
  createPostComment: async (postId: number, content: string, username: string): Promise<Comment> => {
    const response = await api.post<Comment>(`/posts/${postId}/comments`, 
      { content },
      { headers: { 'X-Username': username } }
    );
    return response.data;
  },

  createPollComment: async (pollId: number, content: string, username: string): Promise<Comment> => {
    const response = await api.post<Comment>(`/polls/${pollId}/comments`, 
      { content },
      { headers: { 'X-Username': username } }
    );
    return response.data;
  },

  getPostComments: async (postId: number, username?: string): Promise<CommentListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<CommentListResponse>(`/posts/${postId}/comments`, { headers });
    return response.data;
  },

  getPollComments: async (pollId: number, username?: string): Promise<CommentListResponse> => {
    const headers = username ? { 'X-Username': username } : {};
    const response = await api.get<CommentListResponse>(`/polls/${pollId}/comments`, { headers });
    return response.data;
  },

  deleteComment: async (commentId: number, username: string): Promise<void> => {
    await api.delete(`/comments/${commentId}`, {
      headers: { 'X-Username': username }
    });
  },
};

export default api;