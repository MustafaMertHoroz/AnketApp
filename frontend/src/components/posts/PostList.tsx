import React from 'react';
import PostItem from './PostItem';
import './PostList.css';

import { Post } from '../../services/api';

interface PostListProps {
  posts: Post[];
  currentUsername?: string;
  onPostDeleted?: () => void;
  onPostUpdate?: (updatedPost: Post) => void;
}

const PostList: React.FC<PostListProps> = ({ posts, currentUsername, onPostDeleted, onPostUpdate }) => {
  if (posts.length === 0) {
    return (
      <div className="no-posts">
        <p>Henüz hiç gönderi yok.</p>
      </div>
    );
  }

  return (
    <div className="post-list">
      {posts.map((post) => (
        <PostItem
          key={post.id}
          post={post}
          isOwner={currentUsername === post.username}
          currentUsername={currentUsername}
          onDelete={onPostDeleted}
          onUpdate={onPostUpdate}
        />
      ))}
    </div>
  );
};

export default PostList;