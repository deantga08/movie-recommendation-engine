#!/usr/bin/env python3
"""
Movie Recommendation Engine
Implements hybrid recommendation algorithm using content-based and collaborative filtering
"""

import json
import sys
import math
import argparse
from collections import defaultdict
from typing import Dict, List, Tuple, Set


class MovieRecommender:
    def __init__(self, data_dir: str = "data"):
        self.data_dir = data_dir
        self.users = {}
        self.movies = {}
        self.ratings = defaultdict(dict)  # user_id -> {movie_id: rating}
        self.friends = defaultdict(set)   # user_id -> set of friend_ids
        self.movie_genres = {}           # movie_id -> set of genres
        self.user_ratings = defaultdict(list)  # user_id -> [(movie_id, rating)]
        
        self.load_data()
    
    def load_data(self):
        """Load all data files into memory structures"""
        # Load users
        with open(f"{self.data_dir}/users.json", 'r') as f:
            users_list = json.load(f)
            self.users = {user["user_id"]: user for user in users_list}
        
        # Load movies
        with open(f"{self.data_dir}/movies.json", 'r') as f:
            movies_list = json.load(f)
            self.movies = {movie["movie_id"]: movie for movie in movies_list}
            # Create genre mapping
            for movie in movies_list:
                self.movie_genres[movie["movie_id"]] = set(movie["genres"])
        
        # Load ratings
        with open(f"{self.data_dir}/ratings.json", 'r') as f:
            ratings_list = json.load(f)
            for rating in ratings_list:
                user_id = rating["user_id"]
                movie_id = rating["movie_id"]
                score = rating["rating"]
                self.ratings[user_id][movie_id] = score
                self.user_ratings[user_id].append((movie_id, score))
        
        # Load friends
        with open(f"{self.data_dir}/friends.json", 'r') as f:
            friends_list = json.load(f)
            for friendship in friends_list:
                user_id = friendship["user_id"]
                friend_id = friendship["friend_id"]
                self.friends[user_id].add(friend_id)
    
    def cosine_similarity(self, vector1: Dict[str, float], vector2: Dict[str, float]) -> float:
        """Calculate cosine similarity between two vectors"""
        # Get common keys
        common_items = set(vector1.keys()) & set(vector2.keys())
        if not common_items:
            return 0.0
        
        # Calculate dot product and magnitudes
        dot_product = sum(vector1[item] * vector2[item] for item in common_items)
        magnitude1 = math.sqrt(sum(vector1[item] ** 2 for item in vector1))
        magnitude2 = math.sqrt(sum(vector2[item] ** 2 for item in vector2))
        
        if magnitude1 == 0 or magnitude2 == 0:
            return 0.0
        
        return dot_product / (magnitude1 * magnitude2)
    
    def jaccard_similarity(self, set1: Set, set2: Set) -> float:
        """Calculate Jaccard similarity between two sets"""
        if not set1 or not set2:
            return 0.0
        intersection = len(set1 & set2)
        union = len(set1 | set2)
        return intersection / union if union > 0 else 0.0
    
    def get_user_genre_profile(self, user_id: str) -> Dict[str, float]:
        """Create a genre preference profile for a user based on their ratings"""
        genre_scores = defaultdict(list)
        
        if user_id not in self.ratings:
            return {}
        
        for movie_id, rating in self.ratings[user_id].items():
            if movie_id in self.movie_genres:
                for genre in self.movie_genres[movie_id]:
                    genre_scores[genre].append(rating)
        
        # Calculate average rating per genre
        genre_profile = {}
        for genre, scores in genre_scores.items():
            genre_profile[genre] = sum(scores) / len(scores)
        
        return genre_profile
    
    def content_based_score(self, user_id: str, movie_id: str) -> float:
        """Calculate content-based recommendation score"""
        if user_id not in self.ratings or movie_id not in self.movie_genres:
            return 0.0
        
        user_profile = self.get_user_genre_profile(user_id)
        movie_genres = self.movie_genres[movie_id]
        
        if not user_profile or not movie_genres:
            return 0.0
        
        # Calculate weighted average of genre preferences for this movie
        genre_scores = []
        for genre in movie_genres:
            if genre in user_profile:
                genre_scores.append(user_profile[genre])
        
        if not genre_scores:
            return 0.0
        
        return sum(genre_scores) / len(genre_scores)
    
    def collaborative_filtering_score(self, user_id: str, movie_id: str) -> Tuple[float, List[str]]:
        """Calculate collaborative filtering score using user similarity"""
        if user_id not in self.ratings:
            return 0.0, []
        
        user_ratings = self.ratings[user_id]
        similar_users = []
        weighted_scores = []
        
        # Find users who rated this movie
        for other_user_id, other_ratings in self.ratings.items():
            if other_user_id == user_id or movie_id not in other_ratings:
                continue
            
            # Calculate user similarity based on common ratings
            similarity = self.cosine_similarity(user_ratings, other_ratings)
            
            if similarity > 0.1:  # Minimum similarity threshold
                similar_users.append(other_user_id)
                weighted_scores.append(similarity * other_ratings[movie_id])
        
        if not weighted_scores:
            return 0.0, []
        
        # Weight scores by similarity
        total_similarity = sum(sim for sim, _ in 
                              [(self.cosine_similarity(user_ratings, self.ratings[uid]), 
                                self.ratings[uid][movie_id]) 
                               for uid in similar_users])
        
        if total_similarity == 0:
            return 0.0, similar_users
        
        score = sum(weighted_scores) / total_similarity
        return score, similar_users
    
    def friend_based_score(self, user_id: str, movie_id: str) -> Tuple[float, List[str]]:
        """Calculate recommendation score based on friends' ratings"""
        if user_id not in self.friends:
            return 0.0, []
        
        friend_ratings = []
        friend_names = []
        
        for friend_id in self.friends[user_id]:
            if friend_id in self.ratings and movie_id in self.ratings[friend_id]:
                friend_ratings.append(self.ratings[friend_id][movie_id])
                friend_names.append(self.users[friend_id]["name"] if friend_id in self.users else f"User {friend_id}")
        
        if not friend_ratings:
            return 0.0, []
        
        # Average friends' ratings
        avg_rating = sum(friend_ratings) / len(friend_ratings)
        return avg_rating, friend_names
    
    def get_recommendations(self, user_id: str, num_recommendations: int = 10) -> List[Dict]:
        """Generate hybrid recommendations for a user"""
        if user_id not in self.users:
            return []
        
        # Get movies user hasn't rated
        rated_movies = set(self.ratings.get(user_id, {}).keys())
        unrated_movies = set(self.movies.keys()) - rated_movies
        
        recommendations = []
        
        for movie_id in unrated_movies:
            # Content-based score
            content_score = self.content_based_score(user_id, movie_id)
            
            # Collaborative filtering score
            collab_score, similar_users = self.collaborative_filtering_score(user_id, movie_id)
            
            # Friend-based score
            friend_score, friend_names = self.friend_based_score(user_id, movie_id)
            
            # Hybrid scoring (weighted combination)
            # Weights: content=0.4, collaborative=0.4, friends=0.2
            final_score = (0.4 * content_score + 
                          0.4 * collab_score + 
                          0.2 * friend_score)
            
            # Create explanation
            explanations = []
            if content_score > 0:
                explanations.append(f"content similarity ({content_score:.2f})")
            if collab_score > 0:
                explanations.append(f"similar users ({collab_score:.2f})")
            if friend_score > 0:
                explanations.append(f"friends liked it ({friend_score:.2f})")
            
            explanation = "Based on: " + ", ".join(explanations) if explanations else "General recommendation"
            
            if final_score > 0:  # Only include movies with positive scores
                recommendations.append({
                    "movie_id": movie_id,
                    "title": self.movies[movie_id]["title"],
                    "year": self.movies[movie_id]["year"],
                    "genres": self.movies[movie_id]["genres"],
                    "score": final_score,
                    "explanation": explanation,
                    "content_score": content_score,
                    "collaborative_score": collab_score,
                    "friend_score": friend_score
                })
        
        # Sort by score and return top N
        recommendations.sort(key=lambda x: x["score"], reverse=True)
        return recommendations[:num_recommendations]


def main():
    parser = argparse.ArgumentParser(description='Movie Recommendation Engine')
    parser.add_argument('user_id', help='User ID to generate recommendations for')
    parser.add_argument('--data-dir', default='data', help='Directory containing data files')
    parser.add_argument('--num-recommendations', type=int, default=10, 
                       help='Number of recommendations to return')
    
    args = parser.parse_args()
    
    try:
        recommender = MovieRecommender(args.data_dir)
        recommendations = recommender.get_recommendations(args.user_id, args.num_recommendations)
        
        # Output as JSON for Go service to consume
        result = {
            "user_id": args.user_id,
            "recommendations": [
                {
                    "item_id": rec["movie_id"],
                    "title": rec["title"],
                    "score": round(rec["score"], 3),
                    "reason": rec["explanation"]
                }
                for rec in recommendations
            ]
        }
        
        print(json.dumps(result, indent=2))
        
    except Exception as e:
        error_result = {
            "error": f"Recommendation failed: {str(e)}",
            "user_id": args.user_id,
            "recommendations": []
        }
        print(json.dumps(error_result, indent=2))
        sys.exit(1)


if __name__ == "__main__":
    main()