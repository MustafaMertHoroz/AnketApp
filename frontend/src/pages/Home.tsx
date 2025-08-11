import React, { useState, useEffect } from 'react';
import { postService, Post, pollService, Poll } from '../services/api';
import CreatePost from '../components/posts/CreatePost';
import PostItem from '../components/posts/PostItem';
import CreatePoll from '../components/polls/CreatePoll';
import PollItem from '../components/polls/PollItem';
import './Home.css';

interface HomeProps {
  isLoggedIn: boolean;
  username?: string;
}

type FeedItem = {
  type: 'post' | 'poll';
  data: Post | Poll;
  createdAt: Date;
};

const Home: React.FC<HomeProps> = ({ isLoggedIn, username }) => {
  const [feedItems, setFeedItems] = useState<FeedItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadContent = async (showLoading = true) => {
    try {
      if (showLoading) setLoading(true);
      const [postsResponse, pollsResponse] = await Promise.all([
        postService.getPosts(1, 20, username),
        pollService.getPolls(username)
      ]);
      
      // Debug: Retweet'leri kontrol et
      console.log('Loaded posts:', postsResponse.posts);
      postsResponse.posts.forEach(post => {
        if (post.original_post) {
          console.log(`Retweet found - ID: ${post.id}, Quote: "${post.quote_content}", Original: ${post.original_post.id}`);
        }
      });
      
      // Post'ları ve anketleri birleştir
      const allItems: FeedItem[] = [
        ...postsResponse.posts.map(post => ({
          type: 'post' as const,
          data: post,
          createdAt: new Date(post.created_at)
        })),
        ...pollsResponse.polls.map(poll => ({
          type: 'poll' as const,
          data: poll,
          createdAt: new Date(poll.created_at)
        }))
      ];
      
      // Tarihe göre sırala (en yeni önce)
      allItems.sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime());
      
      setFeedItems(allItems);
    } catch (err) {
      setError('İçerik yüklenemedi');
    } finally {
      if (showLoading) setLoading(false);
    }
  };

  useEffect(() => {
    loadContent();
  }, [username]);

  const handlePostCreated = () => {
    loadContent();
  };

  const handlePostDeleted = () => {
    loadContent();
  };

  const handlePollCreated = () => {
    loadContent();
  };

  const handleVote = async (pollId: number, optionId: number) => {
    if (!username) {
      alert('Oy vermek için giriş yapmalısınız');
      return;
    }

    try {
      await pollService.votePoll(pollId, optionId, username);
      loadContent(false);
    } catch (err: any) {
      console.error('Oy verme hatası:', err);
    }
  };

  if (loading) {
    return <div className="loading">Yükleniyor...</div>;
  }

  if (error) {
    return <div className="error">{error}</div>;
  }

  return (
    <div className="home-container">
      <div className="home-layout">
        <div className="main-feed">
          {isLoggedIn && username && (
            <div className="create-section">
              <CreatePost username={username} onPostCreated={handlePostCreated} />
              <CreatePoll username={username} onPollCreated={handlePollCreated} />
            </div>
          )}
          
          <div className="content-feed">
            {feedItems.map((item, index) => (
              <div key={`${item.type}-${item.data.id}-${index}`}>
                {item.type === 'post' ? (
                  <PostItem
                    post={item.data as Post}
                    isOwner={username === (item.data as Post).username}
                    currentUsername={username}
                    onDelete={handlePostDeleted}
                    onUpdate={() => loadContent(false)}
                  />
                ) : (
                  <PollItem
                    poll={item.data as Poll}
                    currentUsername={username}
                    onVote={() => loadContent(false)}
                  />
                )}
              </div>
            ))}
            
            {feedItems.length === 0 && (
              <div className="empty-state">
                <p>Henüz içerik yok.</p>
                {isLoggedIn && <p>İlk gönderiyi sen paylaş!</p>}
              </div>
            )}
          </div>
        </div>
        
        <div className="sidebar-content">
          <div className="search-section">
            <div className="search-container">
              <input 
                type="text" 
                placeholder="Ara..." 
                className="search-input"
                onKeyPress={(e) => {
                  if (e.key === 'Enter') {
                    const searchValue = (e.target as HTMLInputElement).value.trim();
                    if (searchValue) {
                      window.location.href = `/profile/${searchValue}`;
                    }
                  }
                }}
              />
              <button 
                className="search-button"
                onClick={() => {
                  const input = document.querySelector('.search-input') as HTMLInputElement;
                  const searchValue = input?.value.trim();
                  if (searchValue) {
                    window.location.href = `/profile/${searchValue}`;
                  }
                }}
              >
                🔍
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Home;