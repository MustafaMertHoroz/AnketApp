import React, { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import { communityService, postService, pollService, Community, Post, Poll, PostListResponse, PollListResponse } from '../services/api';
import CreatePost from '../components/posts/CreatePost';
import CreatePoll from '../components/polls/CreatePoll';
import PostItem from '../components/posts/PostItem';
import PollItem from '../components/polls/PollItem';
import './CommunityDetail.css';

type FeedItem = {
  type: 'post' | 'poll';
  data: Post | Poll;
  createdAt: Date;
};

const CommunityDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [community, setCommunity] = useState<Community | null>(null);
  const [feedItems, setFeedItems] = useState<FeedItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [activeTab, setActiveTab] = useState<'posts' | 'about'>('posts');
  const currentUsername = localStorage.getItem('username') || undefined;

  useEffect(() => {
    if (id) {
      loadCommunityData();
    }
  }, [id]);

  const loadCommunityData = async () => {
    try {
      setLoading(true);
      const communityId = parseInt(id!);
      
      // Load community details
      const communityData = await communityService.getCommunityDetail(communityId);
      setCommunity(communityData);
      
      // Load community posts and polls
      let postsResponse: PostListResponse = { posts: [], total: 0 };
      let pollsResponse: PollListResponse = { polls: [], total: 0 };
      
      try {
        postsResponse = await postService.getCommunityPosts(communityId, currentUsername);
      } catch (err) {
        console.error('Error loading community posts:', err);
      }
      
      try {
        pollsResponse = await pollService.getCommunityPolls(communityId, currentUsername);
      } catch (err) {
        console.error('Error loading community polls:', err);
      }
      
      // Combine posts and polls
      const allItems: FeedItem[] = [
        ...(postsResponse.posts || []).map(post => ({
          type: 'post' as const,
          data: post,
          createdAt: new Date(post.created_at)
        })),
        ...(pollsResponse.polls || []).map(poll => ({
          type: 'poll' as const,
          data: poll,
          createdAt: new Date(poll.created_at)
        }))
      ];
      
      // Sort by date (newest first)
      allItems.sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime());
      
      setFeedItems(allItems);
    } catch (err) {
      setError('Topluluk bilgileri yüklenemedi');
    } finally {
      setLoading(false);
    }
  };

  const handleJoinCommunity = async () => {
    if (!currentUsername) {
      alert('Topluluğa katılmak için giriş yapmalısınız');
      return;
    }

    try {
      await communityService.joinCommunity(parseInt(id!), currentUsername);
      loadCommunityData();
    } catch (err) {
      alert('Topluluğa katılınamadı');
    }
  };

  const handleLeaveCommunity = async () => {
    if (!currentUsername) return;

    if (window.confirm('Topluluktan ayrılmak istediğinize emin misiniz?')) {
      try {
        await communityService.leaveCommunity(parseInt(id!), currentUsername);
        loadCommunityData();
      } catch (err) {
        alert('Topluluktan ayrılınamadı');
      }
    }
  };

  const handlePostCreated = () => {
    loadCommunityData();
  };

  const handlePostDeleted = () => {
    loadCommunityData();
  };

  const handlePollCreated = () => {
    loadCommunityData();
  };

  if (loading) {
    return <div className="loading">Yükleniyor...</div>;
  }

  if (error || !community) {
    return <div className="error">{error || 'Topluluk bulunamadı'}</div>;
  }

  return (
    <div className="community-detail-container">
      <div className="community-header">
        <div className="community-info">
          <h1>{community.name}</h1>
          <p>{community.description}</p>
          <div className="community-stats">
            <span>{community.member_count} üye</span>
            <span>{community.post_count} gönderi</span>
          </div>
        </div>
        <div className="community-actions">
          {currentUsername && (
            <>
              {community.is_member ? (
                <button 
                  className="leave-btn"
                  onClick={handleLeaveCommunity}
                >
                  Ayrıl
                </button>
              ) : (
                <button 
                  className="join-btn"
                  onClick={handleJoinCommunity}
                >
                  Katıl
                </button>
              )}
            </>
          )}
        </div>
      </div>

      <div className="community-tabs">
        <button 
          className={`tab ${activeTab === 'posts' ? 'active' : ''}`}
          onClick={() => setActiveTab('posts')}
        >
          Gönderiler
        </button>
        <button 
          className={`tab ${activeTab === 'about' ? 'active' : ''}`}
          onClick={() => setActiveTab('about')}
        >
          Hakkında
        </button>
      </div>

      {activeTab === 'posts' && (
        <div className="community-content">
          {currentUsername && community.is_member && (
            <div className="create-section">
              <CreatePost 
                username={currentUsername} 
                communityId={community.id}
                communityName={community.name}
                onPostCreated={handlePostCreated} 
              />
              <CreatePoll 
                username={currentUsername}
                communityId={community.id}
                communityName={community.name}
                onPollCreated={handlePollCreated}
              />
            </div>
          )}
          
          <div className="content-feed">
            {feedItems.map((item, index) => (
              <div key={`${item.type}-${item.data.id}-${index}`}>
                {item.type === 'post' ? (
                  <PostItem
                    post={item.data as Post}
                    isOwner={currentUsername === (item.data as Post).username}
                    currentUsername={currentUsername}
                    onDelete={handlePostDeleted}
                    onUpdate={() => loadCommunityData()}
                  />
                ) : (
                  <PollItem
                    poll={item.data as Poll}
                    currentUsername={currentUsername}
                    onVote={() => loadCommunityData()}
                  />
                )}
              </div>
            ))}
            
            {feedItems.length === 0 && (
              <div className="empty-state">
                <p>Bu toplulukta henüz gönderi yok.</p>
                {currentUsername && community.is_member && <p>İlk gönderiyi sen paylaş!</p>}
              </div>
            )}
          </div>
        </div>
      )}

      {activeTab === 'about' && (
        <div className="community-about">
          <div className="about-section">
            <h3>Hakkında</h3>
            <p>{community.description}</p>
          </div>
          <div className="about-section">
            <h3>Topluluk Bilgileri</h3>
            <p>Kuruluş tarihi: {new Date(community.created_at).toLocaleDateString('tr-TR')}</p>
            <p>Kurucu: @{community.creator_username}</p>
            <p>Tür: {community.is_private ? 'Özel' : 'Herkese açık'}</p>
          </div>
        </div>
      )}
    </div>
  );
};

export default CommunityDetail;