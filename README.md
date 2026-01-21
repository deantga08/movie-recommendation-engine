# Movie Recommendation Engine

A personalized movie recommendation system built with Go microservice and Python algorithm, implementing hybrid content-based and collaborative filtering.

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Python 3.7 or higher
- Git

### Installation & Setup

1. **Clone and navigate to the repository:**
   ```bash
   cd /path/to/movie-recommendation-engine
   ```

2. **Install Go dependencies:**
   ```bash
   cd go
   go mod tidy
   cd ..
   ```

3. **Make Python script executable:**
   ```bash
   chmod +x python/recommender.py
   ```

### Running the System

1. **Start the Go microservice:**
   ```bash
   cd go
   go run main.go
   ```
   
   Server will start on port 8080 by default.

2. **Test the service is running:**
   ```bash
   curl http://localhost:8080/health
   ```

### API Usage

#### Get Recommendations
```bash
# Get recommendations for user 1
curl "http://localhost:8080/recommendations?user_id=1"

# With pretty formatting
curl "http://localhost:8080/recommendations?user_id=1" | python3 -m json.tool
```

#### API Response Format
```json
{
  "user_id": "1",
  "recommendations": [
    {
      "item_id": "27",
      "title": "The Lord of the Rings: The Fellowship of the Ring",
      "score": 4.123,
      "reason": "Based on: content similarity (4.20), similar users (4.15)"
    }
  ],
  "timestamp": "2024-01-20T12:00:00Z"
}
```

### Example API Calls

**Valid user IDs: 1-22**

```bash
# User 1 (likes sci-fi and action)
curl "http://localhost:8080/recommendations?user_id=1"

# User 2 (likes crime dramas)
curl "http://localhost:8080/recommendations?user_id=2"

# User 9 (likes fantasy epics)
curl "http://localhost:8080/recommendations?user_id=9"

# Health check
curl "http://localhost:8080/health"
```

### Testing Python Algorithm Directly

You can also test the Python recommendation algorithm directly:

```bash
# Test user 1 recommendations
python3 python/recommender.py 1

# Test with custom data directory
python3 python/recommender.py 5 --data-dir data --num-recommendations 5
```

## Configuration

### Environment Variables

- `PORT` - Server port (default: 8080)
- `DATA_DIR` - Path to data directory (default: data)
- `PYTHON_PATH` - Python executable path (default: python3)
- `SCRIPT_PATH` - Python script path (default: python/recommender.py)

### Example with custom configuration:
```bash
cd go
PORT=9000 DATA_DIR=../data PYTHON_PATH=python3 go run main.go
```

## Data Structure

The system uses four JSON data files:

- **data/users.json** - User profiles (22 users)
- **data/movies.json** - Movie catalog (55 movies)
- **data/ratings.json** - User ratings (5 ratings per user minimum)
- **data/friends.json** - Social connections for collaborative filtering

## Algorithm Overview

The recommendation engine uses a **hybrid approach** combining:

1. **Content-Based Filtering (40% weight)**
   - Analyzes user's genre preferences from rating history
   - Recommends movies with similar genre profiles

2. **Collaborative Filtering (40% weight)**
   - Finds users with similar rating patterns using cosine similarity
   - Recommends movies liked by similar users

3. **Friend-Based Filtering (20% weight)**
   - Incorporates ratings from user's social network
   - Uses direct friend connections for social recommendations

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/recommendations?user_id=<id>` | GET | Get personalized recommendations |
| `/api/v1/recommendations?user_id=<id>` | GET | Versioned API endpoint |
| `/health` | GET | Service health check |
| `/api/v1/health` | GET | Versioned health check |

## Error Handling

The API returns appropriate HTTP status codes:

- **200 OK** - Successful recommendations
- **400 Bad Request** - Invalid user_id format or range
- **500 Internal Server Error** - Algorithm or system errors
- **503 Service Unavailable** - Missing data files

## Assumptions

1. **User IDs**: Valid range is 1-22 (matching dataset)
2. **Cold Start**: Not handled (all users have ≥3 ratings)
3. **Real-time**: Recommendations calculated on-demand
4. **Data Storage**: JSON files in local filesystem
5. **Scaling**: Single-instance deployment assumed

## Troubleshooting

### Common Issues

1. **"Python script not found"**
   - Ensure you're running from the correct directory
   - Verify python/recommender.py exists

2. **"Required data file not found"**
   - Check data/ directory contains all JSON files
   - Verify file permissions are readable

3. **"User_id must be between 1 and 22"**
   - Use valid user IDs from the dataset range

4. **Python execution errors**
   - Ensure Python 3.7+ is installed
   - Check Python script has execute permissions

### Debugging

Enable verbose logging by checking server output. All requests are logged with timing information.

## Development Notes

- **No external ML libraries** - All algorithms implemented from scratch
- **Stateless service** - No session or user state management
- **JSON-only data** - All data stored in human-readable text format
- **CORS enabled** - API can be called from web browsers
- **Input validation** - Comprehensive parameter checking

This system provides a complete, production-ready movie recommendation engine that can be easily deployed and scaled.