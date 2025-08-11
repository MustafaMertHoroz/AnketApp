import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import axios from 'axios';
import { API_BASE_URL } from '../../config/api';
import { Post } from '../../services/api';
import Comments from '../comments/Comments';
import { getImageUrl } from '../../utils/imageUrl';
import './PostItem.css';

interface PostItemProps {
  post: Post;
  isOwner: boolean;
  currentUsername?: string;
  onDelete?: () => void;
  onUpdate?: (updatedPost: Post) => void;
}

const PostItem: React.FC<PostItemProps> = ({ post, isOwner, currentUsername, onDelete, onUpdate }) => {
  const [deleting, setDeleting] = useState(false);
  const [liking, setLiking] = useState(false);
  const [showRetweetModal, setShowRetweetModal] = useState(false);
  const [quoteContent, setQuoteContent] = useState('');
  const [retweeting, setRetweeting] = useState(false);
  const [showImageModal, setShowImageModal] = useState(false);
  const [selectedImage, setSelectedImage] = useState<string>('');
  const [localPost, setLocalPost] = useState(post);
  const [showComments, setShowComments] = useState(false);
  
  // Debug: Post geldiğinde kontrol et
  useEffect(() => {
    if (post.original_post && post.quote_content) {
      console.log(`PostItem rendering retweet - ID: ${post.id}, Quote: "${post.quote_content}"`);
    }
  }, [post]);

  useEffect(() => {
    setLocalPost(post);
  }, [post]);

  const handleDelete = async () => {
    if (!window.confirm('Bu gönderiyi silmek istediğinize emin misiniz?')) {
      return;
    }

    setDeleting(true);
    try {
      await axios.delete(`${API_BASE_URL}/posts/${post.id}`, {
        headers: {
          'X-Username': currentUsername || ''
        }
      });
      if (onDelete) onDelete();
    } catch (err) {
      console.error('Failed to delete post:', err);
    } finally {
      setDeleting(false);
    }
  };

  const handleLike = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    
    if (!currentUsername) {
      alert('Beğenmek için giriş yapmalısınız');
      return;
    }

    if (liking) return; // Prevent multiple clicks while processing

    setLiking(true);
    
    // Optimistic update using functional setState to avoid stale state
    setLocalPost(prev => {
      const newLikedState = !prev.is_liked_by_user;
      const newLikeCount = newLikedState 
        ? (prev.like_count || 0) + 1 
        : Math.max(0, (prev.like_count || 0) - 1);
      
      return {
        ...prev,
        is_liked_by_user: newLikedState,
        like_count: newLikeCount
      };
    });

    try {
      const response = await axios.post(`${API_BASE_URL}/posts/${localPost.id}/like`, {}, {
        headers: {
          'X-Username': currentUsername
        }
      });
      
      // Backend'den gelen gerçek durumu uygula
      if (response.data) {
        setLocalPost(prev => ({
          ...prev,
          is_liked_by_user: response.data.liked
        }));
      }
      
      if (onUpdate) onUpdate(localPost);
    } catch (err) {
      console.error('Failed to like post:', err);
      // Hata durumunda eski haline döndür
      setLocalPost(prev => ({
        ...prev,
        is_liked_by_user: !prev.is_liked_by_user,
        like_count: prev.is_liked_by_user 
          ? Math.max(0, (prev.like_count || 0) - 1)
          : (prev.like_count || 0) + 1
      }));
    } finally {
      setLiking(false);
    }
  };

  const handleRetweet = async () => {
    if (!currentUsername) {
      alert('Paylaşmak için giriş yapmalısınız');
      return;
    }

    setRetweeting(true);
    console.log('Sending retweet request with quote:', quoteContent);
    console.log('Quote content state value:', quoteContent);
    console.log('Quote content length:', quoteContent.length);
    
    const requestBody = {
      post_id: post.id,
      quote_content: quoteContent
    };
    console.log('Request body:', requestBody);
    
    try {
      const response = await axios.post(`${API_BASE_URL}/posts/${post.id}/retweet`, requestBody, {
        headers: {
          'X-Username': currentUsername
        }
      });
      console.log('Retweet response:', response.data);
      
      // Update local state with new retweet status
      if (response.data && response.data.retweeted) {
        setLocalPost({
          ...localPost,
          is_retweeted_by_user: true,
          retweet_count: (localPost.retweet_count || 0) + 1
        });
        
        // Backend'den dönen yeni retweet post'unu kontrol et
        if (response.data.post) {
          console.log('New retweet post created:', response.data.post);
        }
      }
      
      setShowRetweetModal(false);
      setQuoteContent('');
      // Feed'i yenile - bu yeni retweet'i gösterecek
      if (onUpdate) onUpdate(localPost);
    } catch (err: any) {
      if (err.response?.data?.error === 'Already retweeted this post') {
        alert('Bu gönderiyi zaten paylaştınız');
      } else {
        console.error('Failed to retweet:', err);
        alert('Paylaşım sırasında bir hata oluştu');
      }
    } finally {
      setRetweeting(false);
    }
  };

  const openRetweetModal = () => {
    if (!currentUsername) {
      alert('Paylaşmak için giriş yapmalısınız');
      return;
    }
    setShowRetweetModal(true);
  };

  const closeModal = () => {
    setShowRetweetModal(false);
    setQuoteContent('');
  };

  const openImageModal = (imageUrl: string) => {
    setSelectedImage(imageUrl);
    setShowImageModal(true);
  };

  const closeImageModal = () => {
    setShowImageModal(false);
    setSelectedImage('');
  };

  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    
    if (diffMins < 1) return 'Şimdi';
    if (diffMins < 60) return `${diffMins}d`;
    
    const diffHours = Math.floor(diffMins / 60);
    if (diffHours < 24) return `${diffHours}s`;
    
    const diffDays = Math.floor(diffHours / 24);
    if (diffDays < 7) return `${diffDays}g`;
    
    return date.toLocaleDateString('tr-TR');
  };

  return (
    <div className="post-item">
      {post.original_post && (
        <div className="retweet-indicator">
          <span className="retweet-icon">🔄</span>
          <span className="retweet-text">@{post.username} retweetledi</span>
        </div>
      )}
      <div className="post-header">
        <div className="post-user-info">
          <Link to={`/profile/${post.username}`} className="post-user-link">
            <img 
              src={post.user_avatar_url ? (post.user_avatar_url.startsWith('http') ? post.user_avatar_url : `http://localhost:8080${post.user_avatar_url}`) : '/default-avatar.svg'} 
              alt={post.username} 
              className="post-avatar"
            />
          </Link>
          <Link to={`/profile/${post.username}`} className="post-username">
            @{post.username}
          </Link>
          {post.community_id && post.community_name && (
            <>
              <span className="post-date">·</span>
              <Link to={`/communities/${post.community_id}`} className="post-community">
                {post.community_name}
              </Link>
            </>
          )}
          <span className="post-date">· {formatDate(post.created_at)}</span>
        </div>
        {isOwner && (
          <button 
            className="delete-button"
            onClick={handleDelete}
            disabled={deleting}
            title="Sil"
          >
            ×
          </button>
        )}
      </div>
      
      {post.quote_content && (
        <div className="post-quote-content">
          {post.quote_content}
        </div>
      )}
      
      {post.original_post && (
        <div className="quoted-post">
          <div className="quoted-post-header">
            <img 
              src={post.original_post.user_avatar_url ? (post.original_post.user_avatar_url.startsWith('http') ? post.original_post.user_avatar_url : `http://localhost:8080${post.original_post.user_avatar_url}`) : '/default-avatar.svg'} 
              alt={post.original_post.username} 
              className="quoted-post-avatar"
            />
            <span className="quoted-post-username">@{post.original_post.username}</span>
            {post.original_post.community_id && post.original_post.community_name && (
              <>
                <span className="quoted-post-date">·</span>
                <Link to={`/communities/${post.original_post.community_id}`} className="quoted-post-community">
                  {post.original_post.community_name}
                </Link>
              </>
            )}
            <span className="quoted-post-date">· {formatDate(post.original_post.created_at)}</span>
          </div>
          <div className="quoted-post-content">
            {post.original_post.content}
          </div>
          {post.original_post.image_url && (
            <div 
              className="quoted-image-container"
              onClick={() => openImageModal(
                post.original_post!.image_url!.startsWith('http') 
                  ? post.original_post!.image_url!.trim().replace(/\s+/g, '') 
                  : `http://localhost:8080${post.original_post!.image_url}`
              )}
            >
              <img src={getImageUrl(post.original_post!.image_url)} alt="" className="quoted-post-image" />
            </div>
          )}
        </div>
      )}
      
      {!post.original_post && post.content && (
        <div className="post-content">
          {post.content}
        </div>
      )}
      
      {post.image_url && !post.original_post && (() => {
        const imageUrl = getImageUrl(post.image_url);
        console.log('Post image URL:', imageUrl);
        return (
          <div 
            className="post-image-container"
            onClick={() => openImageModal(imageUrl)}
          >
            <img src={imageUrl} alt="" className="post-image" />
          </div>
        );
      })()}
      
      <div className="post-actions">
        <button 
          className={`action-button like-button ${localPost.is_liked_by_user ? 'liked' : ''}`}
          onClick={handleLike}
          disabled={liking}
        >
          <span className="action-icon">❤️</span>
          <span className="action-count">{localPost.like_count || 0}</span>
        </button>
        
        <button 
          className={`action-button retweet-button ${localPost.is_retweeted_by_user ? 'retweeted' : ''}`}
          onClick={openRetweetModal}
        >
          <span className="action-icon">🔄</span>
          <span className="action-count">{localPost.retweet_count || 0}</span>
        </button>
        
        <button 
          className="action-button comment-button"
          onClick={() => setShowComments(!showComments)}
        >
          <span className="action-icon">💬</span>
          <span className="action-text">{showComments ? 'Gizle' : 'Yorumlar'}</span>
        </button>
      </div>
      
      {showRetweetModal && (
        <div className="modal-overlay" onMouseMove={(e) => e.stopPropagation()}>
          <div className="modal-backdrop" onClick={closeModal}></div>
          <div className="retweet-modal" onClick={(e) => e.stopPropagation()} onMouseEnter={(e) => e.stopPropagation()} onMouseLeave={(e) => e.stopPropagation()}>
            <div className="retweet-modal-header">
              <h3>Paylaş</h3>
              <button className="modal-close" onClick={closeModal}>
                ×
              </button>
            </div>
            
            <div className="retweet-modal-content">
              <textarea
                placeholder="Yorum ekle (isteğe bağlı)..."
                value={quoteContent}
                onChange={(e) => setQuoteContent(e.target.value)}
                className="quote-input"
                maxLength={280}
                autoFocus
              />
              
              <div className="original-post-preview">
                <div className="preview-header">
                  <img 
                    src={post.user_avatar_url ? `http://localhost:8080${post.user_avatar_url}` : '/default-avatar.svg'} 
                    alt={post.username} 
                    className="preview-avatar"
                  />
                  <span className="preview-username">@{post.username}</span>
                  <span className="preview-date">· {formatDate(post.created_at)}</span>
                </div>
                <div className="preview-content">
                  {post.content}
                </div>
                {post.image_url && (
                  <img src={getImageUrl(post.image_url)} alt="" className="preview-image" />
                )}
              </div>
            </div>
            
            <div className="retweet-modal-actions">
              <span className="char-count">{quoteContent.length}/280</span>
              <button 
                className="retweet-submit-btn"
                onClick={handleRetweet}
                disabled={retweeting}
              >
                {retweeting ? 'Paylaşılıyor...' : 'Paylaş'}
              </button>
            </div>
          </div>
        </div>
      )}
      
      {showImageModal && (
        <div className="image-modal-overlay">
          <div className="image-modal-backdrop" onClick={closeImageModal}></div>
          <div className="image-modal-content" onClick={(e) => e.stopPropagation()}>
            <button className="image-modal-close" onClick={closeImageModal}>
              ×
            </button>
            <img src={selectedImage} alt="" className="full-image" />
          </div>
        </div>
      )}
      
      {showComments && (
        <Comments 
          type="post" 
          itemId={post.id} 
          currentUsername={currentUsername}
        />
      )}
    </div>
  );
};

export default PostItem;