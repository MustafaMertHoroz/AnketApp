import React, { useState, useEffect } from 'react';
import { Comment, commentService } from '../../services/api';
import { getImageUrl } from '../../utils/imageUrl';
import './Comments.css';

interface CommentsProps {
  type: 'post' | 'poll';
  itemId: number;
  currentUsername?: string;
}

const Comments: React.FC<CommentsProps> = ({ type, itemId, currentUsername }) => {
  const [comments, setComments] = useState<Comment[]>([]);
  const [newComment, setNewComment] = useState('');
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    loadComments();
  }, [itemId, type]);

  const loadComments = async () => {
    setLoading(true);
    try {
      const response = type === 'post' 
        ? await commentService.getPostComments(itemId, currentUsername)
        : await commentService.getPollComments(itemId, currentUsername);
      setComments(response.comments);
    } catch (error) {
      console.error('Failed to load comments:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!currentUsername || !newComment.trim()) return;

    setSubmitting(true);
    try {
      const comment = type === 'post'
        ? await commentService.createPostComment(itemId, newComment, currentUsername)
        : await commentService.createPollComment(itemId, newComment, currentUsername);
      
      setComments([comment, ...comments]);
      setNewComment('');
    } catch (error) {
      console.error('Failed to post comment:', error);
      alert('Yorum gönderilemedi');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (commentId: number) => {
    if (!currentUsername || !window.confirm('Yorumu silmek istediğinize emin misiniz?')) return;

    try {
      await commentService.deleteComment(commentId, currentUsername);
      setComments(comments.filter(c => c.id !== commentId));
    } catch (error) {
      console.error('Failed to delete comment:', error);
      alert('Yorum silinemedi');
    }
  };

  return (
    <div className="comments-section">
      <h4 className="comments-title">Yorumlar ({comments.length})</h4>
      
      {currentUsername && (
        <form className="comment-form" onSubmit={handleSubmit}>
          <textarea
            className="comment-input"
            placeholder="Yorum yaz..."
            value={newComment}
            onChange={(e) => setNewComment(e.target.value)}
            maxLength={500}
            rows={2}
          />
          <div className="comment-form-actions">
            <span className="comment-length">{newComment.length}/500</span>
            <button 
              type="submit" 
              className="comment-submit-btn"
              disabled={!newComment.trim() || submitting}
            >
              {submitting ? 'Gönderiliyor...' : 'Gönder'}
            </button>
          </div>
        </form>
      )}

      {loading ? (
        <div className="comments-loading">Yorumlar yükleniyor...</div>
      ) : comments.length === 0 ? (
        <div className="no-comments">Henüz yorum yok</div>
      ) : (
        <div className="comments-list">
          {comments.map((comment) => (
            <div key={comment.id} className="comment-item">
              <div className="comment-header">
                <div className="comment-user-info">
                  <span className="comment-avatar">
                    {comment.user_avatar ? (
                      <img src={getImageUrl(comment.user_avatar)} alt={comment.username} />
                    ) : '👤'}
                  </span>
                  <span className="comment-username">@{comment.username}</span>
                  <span className="comment-date">
                    {new Date(comment.created_at).toLocaleDateString('tr-TR')}
                  </span>
                </div>
                {comment.is_owner && (
                  <button 
                    className="comment-delete-btn"
                    onClick={() => handleDelete(comment.id)}
                  >
                    🗑️
                  </button>
                )}
              </div>
              <div className="comment-content">{comment.content}</div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default Comments;