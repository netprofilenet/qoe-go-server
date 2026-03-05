# QOE Web Frontend

A modern, Cloudflare-inspired single-page web application for real-time network quality testing.

## Features

- **Real-time Testing**: Download/Upload bandwidth, Latency, Jitter, Packet Loss measurements
- **Live Charts**: Real-time bandwidth visualization using Chart.js
- **Quality Score**: Overall connection quality rating (0-100)
- **Mobile Responsive**: Works on desktop, tablet, and mobile devices
- **Modern UI**: Clean gradient design with smooth animations
- **Detailed Metrics**: Expandable view showing per-sample breakdowns
- **Export Results**: Download test results as JSON

## Quick Start

### 1. Start the Server

```bash
./bin/qoe-server
```

The server will start on `http://localhost:3000` by default.

### 2. Open the Web Interface

Open your browser and navigate to:

```
http://localhost:3000/
```

### 3. Run a Test

Click the **"Start Test"** button to begin measuring your connection quality.

The test will automatically:
1. Measure idle latency (20 samples)
2. Measure download bandwidth (progressive file sizes)
3. Measure upload bandwidth (progressive file sizes)
4. Measure loaded latency (during bandwidth tests)
5. Measure packet loss (100 packets over 10 seconds via WebRTC)
6. Calculate quality score and detailed statistics

## Test Metrics

### Primary Metrics

- **Download**: Download bandwidth in Mbps (90th percentile)
- **Upload**: Upload bandwidth in Mbps (90th percentile)
- **Latency**: Idle round-trip time in milliseconds (median)
- **Jitter**: Latency variation in milliseconds (standard deviation)
- **Packet Loss**: Percentage of lost packets
- **Quality Score**: Overall connection quality (0-100)

### Quality Score Breakdown

The quality score starts at 100 and deducts points for:
- High latency (>100ms): -20 points
- High bufferbloat (>50ms): -30 points
- Packet loss (>1%): -25 points
- Low bandwidth (<10 Mbps): -25 points

**Score Ranges**:
- 80-100: Excellent
- 60-79: Good
- 40-59: Fair
- 0-39: Poor

## Architecture

### Single File Design

The entire frontend is contained in a single `index.html` file (~50KB) with:
- Inline CSS for styling
- Inline JavaScript for test logic
- Chart.js loaded from CDN

This makes it easy to:
- Deploy to any web server
- Host on CDN
- Embed in applications
- Run without build tools

### Technology Stack

- **HTML5**: Semantic markup
- **CSS3**: Modern styling with gradients, flexbox, and animations
- **Vanilla JavaScript (ES6+)**: No frameworks required
- **Chart.js 4.4.0**: Real-time chart visualization
- **WebRTC API**: Native browser packet loss testing
- **Fetch API**: HTTP bandwidth and latency testing

## How It Works

### Bandwidth Testing

The frontend uses the same progressive algorithm as the Go CLI client:

1. **Download Test**:
   - Requests files from `/__down?bytes=<size>`
   - Progressive sizes: 100KB → 250MB
   - 3 samples per size
   - Early termination when request takes ≥1 second
   - Uses 90th percentile for final result

2. **Upload Test**:
   - Generates random data using `crypto.getRandomValues()`
   - POSTs to `/__up` endpoint
   - Same progressive sizing and sampling
   - Uses 90th percentile for final result

### Latency Testing

1. **Idle Latency**:
   - 20 samples before bandwidth tests
   - 100ms interval between probes
   - Uses median for final result

2. **Loaded Latency**:
   - Runs concurrently during bandwidth tests
   - 400ms interval between probes
   - Uses median for final result
   - Bufferbloat = Loaded - Idle latency

### Packet Loss Testing

Uses WebRTC Data Channels:
1. Connects to WebSocket signaling endpoint (`/signaling`)
2. Creates RTCPeerConnection
3. Exchanges SDP offer/answer
4. Opens unreliable data channel (ordered=false, maxRetransmits=0)
5. Sends 100 packets over 10 seconds
6. Calculates loss ratio based on received ACKs

## Server Configuration

### Custom Port

```bash
./bin/qoe-server --port 8080
```

Then access at `http://localhost:8080/`

### Custom Host

```bash
./bin/qoe-server --host 0.0.0.0 --port 3000
```

### Multiple Servers

The frontend automatically detects the server URL from `window.location.origin`.

To test against a different server, you can modify the `API_BASE` variable in the HTML file.

## Browser Compatibility

### Required Features

- Fetch API
- WebRTC (RTCPeerConnection, RTCDataChannel)
- ES6+ JavaScript (async/await, arrow functions, classes)
- Canvas (for Chart.js)

### Supported Browsers

- Chrome/Edge 80+
- Firefox 75+
- Safari 14+
- Mobile browsers (iOS Safari, Chrome Mobile)

### Graceful Degradation

If WebRTC is not supported, the packet loss test will fail gracefully with an error message, but other tests will continue to work.

## Deployment Options

### Option 1: Integrated (Recommended)

Run the QOE server and access the web interface:

```bash
./bin/qoe-server
# Open http://localhost:3000/
```

### Option 2: Standalone Static Hosting

Copy `index.html` to any web server:

```bash
# Apache
cp web/index.html /var/www/html/speedtest.html

# Nginx
cp web/index.html /usr/share/nginx/html/speedtest.html

# Python SimpleHTTPServer
cd web
python3 -m http.server 8000
```

Then configure the API endpoint by modifying the `API_BASE` variable.

### Option 3: CDN Hosting

Upload `index.html` to any CDN and configure the API endpoint.

## Customization

### Changing Colors

Edit the CSS gradient variables in the `<style>` section:

```css
/* Primary gradient */
background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);

/* Success gradient */
background: linear-gradient(135deg, #84fab0 0%, #8fd3f4 100%);
```

### Changing Test Configuration

Edit the `CONFIG` object in the JavaScript:

```javascript
const CONFIG = {
    downloadSizes: [100000, 1000000, 10000000, 25000000, 100000000, 250000000],
    uploadSizes: [100000, 1000000, 10000000, 25000000, 100000000],
    samplesPerSize: 3,
    bandwidthFinishDuration: 1000, // 1 second
    idleLatencyCount: 20,
    idleLatencyInterval: 100, // ms
    loadedLatencyInterval: 400, // ms
    packetLossCount: 100,
    packetLossDuration: 10000, // 10 seconds
};
```

### Adding Custom Metrics

You can extend the test by:
1. Adding new metric cards in the HTML
2. Implementing new measurement functions in JavaScript
3. Updating the results display logic

## Troubleshooting

### "Connection Refused" Error

Make sure the server is running:

```bash
./bin/qoe-server
```

Check the console output to confirm the server started.

### WebRTC Packet Loss Test Fails

1. Check if WebRTC is supported in your browser
2. Check console for errors
3. Verify WebSocket signaling endpoint is accessible
4. Check firewall settings (STUN/TURN connectivity)

### Charts Not Displaying

1. Check browser console for Chart.js errors
2. Verify CDN connectivity (Chart.js loads from jsdelivr.net)
3. Try a hard refresh (Ctrl+F5 or Cmd+Shift+R)

### Slow Test Performance

- Localhost tests will be very fast (< 1 second)
- Remote server tests depend on actual network speed
- Mobile networks may take longer
- Check browser DevTools Network tab for request timing

## API Endpoints

The frontend communicates with these server endpoints:

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/__down?bytes=N` | GET | Download test data |
| `/__up` | POST | Upload test endpoint |
| `/__latency` | GET | Latency probe |
| `/__info` | GET | Server information |
| `/__health` | GET | Health check |
| `/signaling` | WebSocket | WebRTC signaling |

## Advanced Features

### Share Results

Click **"Share Results"** after a test completes to download a JSON file with:
- Download/Upload speeds
- Latency metrics
- Jitter
- Packet loss
- Quality score
- Timestamp

### Detailed Metrics

Click **"Detailed Metrics"** to expand a view showing:
- Per-sample download measurements
- Per-sample upload measurements
- Latency breakdown (idle vs loaded)
- Bufferbloat calculation
- Packet loss details

### Stop Test

Click **"Stop Test"** to abort a running test at any time.

## Performance Notes

- **Test Duration**: Typically 10-30 seconds depending on connection speed
- **Data Usage**: ~50-500MB depending on connection speed (faster = more data)
- **CPU Usage**: Moderate during testing (chart updates, calculations)
- **Memory Usage**: Low (~10-20MB)

## Comparison with CLI Tool

The web frontend produces identical results to the CLI tool (`./bin/qoe test`) because:
- Uses the same API endpoints
- Uses the same test configuration
- Uses the same statistical calculations (90th percentile, median)
- Uses the same quality score algorithm

The only difference is the user interface (visual charts vs JSON output).

## License

Same as the QOE project.

## Contributing

To modify the frontend:
1. Edit `web/index.html`
2. Test locally by running `./bin/qoe-server`
3. Open `http://localhost:3000/`
4. Refresh to see changes

No build step required - just edit and refresh!
