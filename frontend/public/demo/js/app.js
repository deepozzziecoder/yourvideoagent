// Demo Application Main Logic
class DemoApp {
    constructor() {
        this.currentMode = this.getModeFromURL() || 'interview';
        this.currentData = null;
        this.currentTranscriptIndex = 0;
        this.currentInsightIndex = 0;
        this.startTime = Date.now();
        this.isRunning = true;
        this.activeFilter = 'all';
        this.allInsights = [];
        
        this.init();
    }

    // Initialize the application
    init() {
        this.initializeData();
        this.setupEventListeners();
        this.updateUI();
        this.startSimulation();
        this.startDurationTimer();
    }

    // Get mode from URL parameter
    getModeFromURL() {
        const urlParams = new URLSearchParams(window.location.search);
        return urlParams.get('mode');
    }

    // Initialize current data based on mode
    initializeData() {
        this.currentData = window.DemoData[this.currentMode];
        if (!this.currentData) {
            this.currentMode = 'interview';
            this.currentData = window.DemoData.interview;
        }
    }

    // Setup all event listeners
    setupEventListeners() {
        // Mode toggle button
        const modeToggle = document.getElementById('mode-toggle');
        if (modeToggle) {
            modeToggle.addEventListener('click', () => this.switchMode());
        }

        // Stop button
        const stopBtn = document.getElementById('stop-btn');
        if (stopBtn) {
            stopBtn.addEventListener('click', () => this.stopSimulation());
        }

        // Window resize handler for mobile responsiveness
        window.addEventListener('resize', DemoUtils.debounce(() => {
            this.handleResize();
        }, 250));
    }

    // Switch between demo modes
    switchMode() {
        const modes = ['interview', 'sales', 'support', 'meeting'];
        const currentIndex = modes.indexOf(this.currentMode);
        const nextIndex = (currentIndex + 1) % modes.length;
        this.currentMode = modes[nextIndex];
        
        this.reset();
        this.initializeData();
        this.updateUI();
        
        if (this.isRunning) {
            this.startSimulation();
        }
    }

    // Reset application state
    reset() {
        this.currentTranscriptIndex = 0;
        this.currentInsightIndex = 0;
        this.startTime = Date.now();
        this.allInsights = [];
        this.activeFilter = 'all';
        this.clearContent();
    }

    // Clear all content
    clearContent() {
        const transcriptContainer = document.getElementById('transcript-container');
        const insightsContainer = document.getElementById('insights-container');
        
        if (transcriptContainer) {
            transcriptContainer.innerHTML = '';
        }
        
        if (insightsContainer) {
            insightsContainer.innerHTML = this.createEmptyState();
        }
    }

    // Create empty state for insights
    createEmptyState() {
        return `
            <div class="empty-state">
                <svg class="empty-state-icon" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z"></path>
                </svg>
                <p>AI insights will appear here as the conversation progresses...</p>
            </div>
        `;
    }

    // Update all UI elements
    updateUI() {
        this.updateHeader();
        this.updateParticipantInfo();
        this.updateFilterTabs();
        this.updateModeToggle();
    }

    // Update header information
    updateHeader() {
        const config = DemoUtils.getModeConfig(this.currentMode);
        
        const sessionBadge = document.getElementById('session-type-badge');
        if (sessionBadge) {
            sessionBadge.textContent = this.currentMode.toUpperCase();
            sessionBadge.className = `badge ${config.badgeClass}`;
        }

        const sessionTitle = document.getElementById('session-title');
        if (sessionTitle) {
            sessionTitle.textContent = this.currentData.title;
        }
    }

    // Update participant information
    updateParticipantInfo() {
        const participantName = document.getElementById('participant-name');
        const participantEmail = document.getElementById('participant-email');
        const roleLabel = document.getElementById('role-label');
        const roleValue = document.getElementById('role-value');

        if (participantName) participantName.textContent = this.currentData.participantName;
        if (participantEmail) participantEmail.textContent = this.currentData.participantEmail;
        if (roleLabel) roleLabel.textContent = this.currentData.roleLabel;
        if (roleValue) roleValue.textContent = this.currentData.roleValue;
    }

    // Update filter tabs
    updateFilterTabs() {
        const filterContainer = document.getElementById('filter-tabs');
        if (!filterContainer) return;

        filterContainer.innerHTML = '';
        
        this.currentData.filters.forEach((filter, index) => {
            const button = document.createElement('button');
            button.className = `filter-tab ${index === 0 ? 'active' : ''}`;
            button.setAttribute('data-filter', filter);
            
            const label = DemoUtils.formatFilterName(filter);
            button.innerHTML = `
                <span>${label}</span>
                <span id="count-${filter}" class="filter-count">0</span>
            `;
            
            button.addEventListener('click', () => this.setActiveFilter(filter, button));
            filterContainer.appendChild(button);
        });
    }

    // Update mode toggle button
    updateModeToggle() {
        const modeToggle = document.getElementById('mode-toggle');
        if (modeToggle) {
            const modes = ['interview', 'sales', 'support', 'meeting'];
            const nextMode = modes[(modes.indexOf(this.currentMode) + 1) % modes.length];
            modeToggle.title = `Switch to ${DemoUtils.capitalizeWords(nextMode)} mode`;
        }
    }

    // Set active filter
    setActiveFilter(filter, buttonElement) {
        // Update button states
        const allTabs = document.querySelectorAll('.filter-tab');
        allTabs.forEach(tab => tab.classList.remove('active'));
        buttonElement.classList.add('active');

        this.activeFilter = filter;
        this.filterInsights();
        this.updateFilterCounts();
    }

    // Filter insights based on active filter
    filterInsights() {
        const insights = document.querySelectorAll('.ai-insight');
        insights.forEach(insight => {
            const shouldShow = this.activeFilter === 'all' || insight.dataset.type === this.activeFilter;
            insight.style.display = shouldShow ? 'block' : 'none';
        });
    }

    // Update filter counts
    updateFilterCounts() {
        this.currentData.filters.forEach(filter => {
            const count = filter === 'all' 
                ? this.allInsights.length 
                : this.allInsights.filter(i => i.type === filter).length;
            
            const countElement = document.getElementById(`count-${filter}`);
            if (countElement) {
                countElement.textContent = count;
            }
        });
    }

    // Create transcript item
    createTranscriptItem(transcript, isLatest = false) {
        const item = document.createElement('div');
        item.className = `transcript-bubble ${isLatest ? 'typing-indicator' : ''}`;
        
        item.innerHTML = `
            <div class="transcript-meta">
                <span class="speaker-name">${DemoUtils.escapeHtml(transcript.speaker)}</span>
                <span class="confidence-score">95%</span>
                <span class="timestamp">${DemoUtils.formatTimestamp(transcript.timestamp, this.startTime)}</span>
            </div>
            <p class="transcript-text">${DemoUtils.escapeHtml(transcript.text)}</p>
            ${isLatest ? DemoUtils.createTypingIndicator() : ''}
        `;
        
        return item;
    }

    // Create insight item
    createInsightItem(insight) {
        const item = document.createElement('div');
        item.className = `ai-insight ${DemoUtils.getSeverityClass(insight.severity)}`;
        item.dataset.type = insight.type;
        
        const suggestions = insight.suggestions ? 
            insight.suggestions.map(s => `<li class="suggestion-item">${DemoUtils.escapeHtml(s)}</li>`).join('') : '';
        
        item.innerHTML = `
            <div class="insight-header">
                ${DemoUtils.getInsightIcon(insight.type)}
                <div class="insight-content">
                    <div class="insight-title-row">
                        <h4 class="insight-title">${DemoUtils.escapeHtml(insight.title)}</h4>
                        <span class="confidence-score ${DemoUtils.getConfidenceClass(insight.confidence)}">
                            ${Math.round(insight.confidence * 100)}%
                        </span>
                    </div>
                    
                    ${suggestions ? `
                        <div class="insight-suggestions">
                            <div class="suggestions-title">Next Actions:</div>
                            <ul class="suggestions-list">${suggestions}</ul>
                        </div>
                        <button class="expand-btn">Show details</button>
                        <div class="insight-details hidden">${DemoUtils.escapeHtml(insight.description)}</div>
                    ` : `
                        <p class="insight-description">${DemoUtils.escapeHtml(insight.description)}</p>
                    `}
                </div>
                <div class="insight-timestamp">
                    ${DemoUtils.formatTimestamp(insight.timestamp, this.startTime)}
                </div>
            </div>
        `;
        
        // Add expand/collapse functionality
        const expandBtn = item.querySelector('.expand-btn');
        if (expandBtn) {
            expandBtn.addEventListener('click', () => {
                const details = item.querySelector('.insight-details');
                if (details) {
                    details.classList.toggle('hidden');
                    expandBtn.textContent = details.classList.contains('hidden') ? 'Show details' : 'Hide details';
                }
            });
        }
        
        return item;
    }

    // Add transcript to the container
    addTranscript(transcript, isLatest = false) {
        const container = document.getElementById('transcript-container');
        if (!container) return;

        // Remove previous typing indicators
        const previousTyping = container.querySelectorAll('.typing-indicator');
        previousTyping.forEach(item => {
            item.classList.remove('typing-indicator');
            const indicator = item.querySelector('.typing-dots');
            if (indicator) {
                indicator.remove();
            }
        });

        const item = this.createTranscriptItem(transcript, isLatest);
        container.appendChild(item);
        
        if (isLatest) {
            DemoUtils.animateIn(item);
        }
        
        DemoUtils.smoothScrollToBottom(container);
    }

    // Add insight to the container
    addInsight(insight) {
        const container = document.getElementById('insights-container');
        if (!container) return;

        this.allInsights.push(insight);
        
        // Remove empty state
        const emptyState = container.querySelector('.empty-state');
        if (emptyState) {
            emptyState.remove();
        }
        
        const item = this.createInsightItem(insight);
        container.appendChild(item);
        
        DemoUtils.animateIn(item, 200);
        
        this.updateFilterCounts();
        this.filterInsights();
        DemoUtils.smoothScrollToBottom(container);
    }

    // Update duration display
    updateDuration() {
        if (!this.isRunning) return;
        
        const elapsed = Math.floor((Date.now() - this.startTime) / 1000);
        const durationElement = document.getElementById('duration');
        if (durationElement) {
            durationElement.textContent = DemoUtils.formatTime(elapsed);
        }
    }

    // Start duration timer
    startDurationTimer() {
        setInterval(() => this.updateDuration(), 1000);
    }

    // Main simulation loop
    startSimulation() {
        if (!this.isRunning) return;

        const runLoop = () => {
            if (!this.isRunning) return;

            const currentTime = Date.now() - this.startTime;

            // Add transcripts
            if (this.currentTranscriptIndex < this.currentData.transcripts.length) {
                const transcript = this.currentData.transcripts[this.currentTranscriptIndex];
                if (currentTime >= transcript.timestamp) {
                    const isLatest = this.currentTranscriptIndex === this.currentData.transcripts.length - 1;
                    this.addTranscript(transcript, isLatest);
                    this.currentTranscriptIndex++;
                }
            }

            // Add insights
            if (this.currentInsightIndex < this.currentData.insights.length) {
                const insight = this.currentData.insights[this.currentInsightIndex];
                if (currentTime >= insight.timestamp) {
                    this.addInsight(insight);
                    this.currentInsightIndex++;
                }
            }

            // Continue simulation
            if (this.currentTranscriptIndex < this.currentData.transcripts.length || 
                this.currentInsightIndex < this.currentData.insights.length) {
                setTimeout(runLoop, 1000);
            } else {
                // Simulation complete
                setTimeout(() => this.completeSimulation(), 3000);
            }
        };

        runLoop();
    }

    // Complete the simulation
    completeSimulation() {
        const sessionStatus = document.getElementById('session-status');
        const botStatus = document.getElementById('bot-status-text');
        const botIndicator = document.getElementById('bot-status-indicator');

        if (sessionStatus) {
            sessionStatus.textContent = 'completed';
            sessionStatus.className = 'badge badge-success';
        }

        if (botStatus) {
            botStatus.textContent = 'Completed';
        }

        if (botIndicator) {
            botIndicator.className = 'status-dot inactive';
        }
    }

    // Stop the simulation
    stopSimulation() {
        this.isRunning = false;
        
        const stopBtn = document.getElementById('stop-btn');
        if (stopBtn) {
            stopBtn.textContent = 'Recording Stopped';
            stopBtn.disabled = true;
            stopBtn.className = 'btn btn-secondary';
        }

        this.completeSimulation();
    }

    // Handle window resize
    handleResize() {
        // Adjust container heights on mobile
        if (DemoUtils.isMobile()) {
            const containers = document.querySelectorAll('.transcript-container, .insights-container');
            containers.forEach(container => {
                container.style.height = '250px';
            });
        }
    }
}

// Initialize the app when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.demoApp = new DemoApp();
});
