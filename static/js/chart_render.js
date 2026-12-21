// chart_render.js

window.hoveredPoint = null
window.point = null
window.hoveredTrendline = null
window.hoveredTrendlinePoint = null
window.hoveredSubtrendPoint = null
window.trendlinePoints = []
window.subtrendPoints = []
window.trendstartlines = []
window.trendlinePath = []
window.pinnedTrends = window.pinnedTrends || []
var price = 0.0

window.canvas = document.getElementById('candlestickChart');
window.ctx = canvas.getContext('2d');

window.chartState = null;

// Swing dots
function swingLabelColor(label, fallback) {
    switch (label) {
        case 'HH': return 'green';
        case 'LL': return 'red';
        case 'HL': return 'gold';
        case 'LH': return 'gold';
        default: return fallback || 'white';
    }
}

function swingRole(label) {
    if (label === 'HL' || label === 'LH') return 'contained';
    if (label === 'HH' || label === 'LL') return 'structure';
    return '';
}

function pushTrendPoint(x, y, trend, index, type, price, label, width, height, margin) {
    if (x < margin || x > width - margin || y < margin || y > height - margin) return;
    trendlinePoints.push({ x, y, trend, index, type, price, label: label || '' });
}

function isSwingLabel(label) {
    return label === 'HH' || label === 'LL' || label === 'HL' || label === 'LH';
}

function drawLabeledNode(ctx, node, trend, index, type, width, height, margin, minPrice, maxPrice, viewStart, viewEnd) {
    if (!node || node.time == null || node.point == null || !isSwingLabel(node.label)) return;
    const x = xFromTimestamp(node.time, width, margin, viewStart, viewEnd);
    const y = height - margin - ((node.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
    const isHovered = window.hoveredTrendlinePoint &&
        window.hoveredTrendlinePoint.trend === trend &&
        window.hoveredTrendlinePoint.type === type &&
        window.hoveredTrendlinePoint.label === node.label &&
        window.hoveredTrendlinePoint.price === node.point;
    ctx.beginPath();
    ctx.arc(x, y, isHovered ? 7 : (type === 'contained' ? 3 : 4), 0, 2 * Math.PI);
    ctx.fillStyle = swingLabelColor(node.label, node.color);
    ctx.fill();
    pushTrendPoint(x, y, trend, index, type, node.point, node.label, width, height, margin);
}

function drawTrendSwingDots(ctx, trend, index, width, height, margin, minPrice, maxPrice, viewStart, viewEnd) {
    if (!trend) return;
    drawLabeledNode(ctx, trend.start, trend, index, 'start', width, height, margin, minPrice, maxPrice, viewStart, viewEnd);
    drawLabeledNode(ctx, trend.end, trend, index, 'end', width, height, margin, minPrice, maxPrice, viewStart, viewEnd);
    (trend.contained || []).forEach(pt => {
        drawLabeledNode(ctx, pt, trend, index, 'contained', width, height, margin, minPrice, maxPrice, viewStart, viewEnd);
    });
}

window.updateChartState = function (ctx, width, height, margin, minPrice, maxPrice, firstCandleTime, lastCandleTime, trendlines) {
    chartState = {
        ctx,
        width,
        height,
        margin,
        minPrice,
        maxPrice,
        firstCandleTime,
        lastCandleTime,
        trendlines
    };
};

window.drawCandlestickChart = function (data, start, end) {
    if (!Array.isArray(data) || !data.length) return;
    if (!canvas || canvas.offsetWidth <= 0 || canvas.offsetHeight <= 0) return;
    canvas.width = canvas.offsetWidth;
    canvas.height = canvas.offsetHeight;
    
    ctx.clearRect(0, 0, canvas.width, canvas.height);

    const width = canvas.width;
    const height = canvas.height;
    const margin = 50;

    const sliceStart = Math.max(0, Math.floor(start));
    const sliceEnd = Math.min(data.length, Math.ceil(end));
    const visibleData = data.slice(sliceStart, sliceEnd);
    if (!visibleData.length) return;

    const viewCount = Math.max(1, end - start);
    const candleWidth = (width - 2 * margin) / viewCount;
    const firstCandleTime = visibleData[0].Timestamp;
    const lastCandleTime = visibleData[visibleData.length - 1].Timestamp;

    const dataMin = Math.min(...visibleData.map(d => d.Low));
    const dataMax = Math.max(...visibleData.map(d => d.High));
    let minPrice, maxPrice;
    const ps = window.priceScale || { mode: 'auto', padding: 0.08 };
    if (ps.mode === 'manual' && ps.min != null && ps.max != null && ps.max > ps.min) {
        minPrice = ps.min;
        maxPrice = ps.max;
    } else {
        const pad = (dataMax - dataMin) * (ps.padding ?? 0.08) || dataMin * 0.001;
        minPrice = dataMin - pad;
        maxPrice = dataMax + pad;
        if (ps.mode !== 'manual') {
            ps.min = minPrice;
            ps.max = maxPrice;
        }
    }

    window.chartState = window.chartState || {}

    window.updateChartState(ctx, width, height, margin, minPrice, maxPrice, firstCandleTime, lastCandleTime, window.trendlines || []);

    // Draw candles
    visibleData.forEach((d, i) => {
        const barIndex = sliceStart + i;
        const x = margin + (barIndex - start) * candleWidth;
        const openY = height - margin - ((d.Open - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        const closeY = height - margin - ((d.Close - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        const highY = height - margin - ((d.High - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        const lowY = height - margin - ((d.Low - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);

        // Draw candlestick
        ctx.beginPath();
        ctx.moveTo(x + candleWidth / 2, highY);
        ctx.lineTo(x + candleWidth / 2, lowY);
        ctx.strokeStyle = 'gray';
        ctx.stroke();

        ctx.beginPath();
        ctx.rect(x, Math.min(openY, closeY), candleWidth, Math.abs(openY - closeY));
        ctx.fillStyle = d.Close >= d.Open ? 'green' : 'red';
        ctx.strokeStyle = 'black';
        ctx.fill();
        ctx.stroke();
    });

    // Draw fills
    // console.log("Current Fills:", current_fills)
    if (current_fills) {
        current_fills.forEach(fill => {
            let fillTime;

            if (typeof fill.time === 'string' && fill.time.includes('-')) {
                // Looks like ISO / date string
                fillTime = new Date(fill.time).getTime() / 1000;
            } else {
                // Assume it's unix timestamp in seconds (number or numeric string)
                const timestamp = Number(fill.time);
                fillTime = Number.isFinite(timestamp) ? timestamp : NaN;
            }
            if (!Number.isFinite(fillTime)) return;
            const fillPrice = Number(fill.price ?? fill.Price);
            if (!Number.isFinite(fillPrice)) return;
            const xPosition = xFromTimestamp(fillTime, width, margin, start, end);
            const fillY = height - margin - ((fillPrice - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            // console.log("FILL:", fill.time, xPosition)

            ctx.beginPath();
            ctx.arc(xPosition, fillY, 4, 0, 2 * Math.PI);
            const fillSide = (fill.side ?? fill.Side ?? '').toString().toLowerCase();
            ctx.fillStyle = fillSide === 'buy' ? 'lime' : 'red';
            ctx.fill();
        });
    }

    // Draw orders
    // console.log("Current Orders", current_orders)
    const rightLabelYs = [];
    if (current_orders) {
        current_orders.forEach(order => {
            const orderPrice = Number(order.Price ?? order.price);
            if (!Number.isFinite(orderPrice)) return;
            const orderY = height - margin - ((orderPrice - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            const orderSide = (order.Side ?? order.side ?? '').toString().toLowerCase();
            const isBuy = orderSide === 'buy';
            ctx.beginPath();
            ctx.moveTo(margin, orderY);
            ctx.lineTo(width - margin, orderY);
            ctx.strokeStyle = isBuy ? 'rgba(0, 255, 0, 0.5)' : 'rgba(255, 0, 0, 0.5)';
            ctx.stroke();

            // Price label, kept inside the plot and nudged so overlapping orders stay readable.
            const label = `${orderSide ? orderSide.toUpperCase() + ' ' : ''}${orderPrice.toFixed(2)}`;
            ctx.font = 'bold 12px Arial';
            let labelY = Math.max(margin + 12, Math.min(height - margin - 2, orderY - 5));
            while (rightLabelYs.some(y => Math.abs(y - labelY) < 14)) {
                labelY -= 14;
            }
            rightLabelYs.push(labelY);
            const labelW = ctx.measureText(label).width;
            ctx.fillStyle = isBuy ? '#00ff00' : '#ff5c5c';
            ctx.fillText(label, width - margin - labelW - 6, labelY);
        });
    }

    // Draw position entry levels
    if (window.current_positions) {
        window.current_positions.forEach(pos => {
            const entry = Number(pos.avg_entry_price);
            if (!Number.isFinite(entry) || entry <= 0) return;
            const qty = Number(pos.qty) || 0;
            const qtyText = Number.isInteger(qty)
                ? String(qty)
                : qty.toFixed(4).replace(/0+$/, '').replace(/\.$/, '');
            const pl = Number(pos.unrealized_pl) || 0;
            const plpc = Number(pos.unrealized_plpc) || 0;
            const side = (pos.side || '').toString().toUpperCase();

            const posY = height - margin - ((entry - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            ctx.save();
            ctx.beginPath();
            ctx.setLineDash([8, 4]);
            ctx.lineWidth = 1.5;
            ctx.strokeStyle = 'rgba(0, 209, 255, 0.85)';
            ctx.moveTo(margin, posY);
            ctx.lineTo(width - margin, posY);
            ctx.stroke();
            ctx.restore();

            const plText = (pl !== 0 || plpc !== 0)
                ? ` \u00b7 ${pl >= 0 ? '+' : ''}${pl.toFixed(2)} (${plpc >= 0 ? '+' : ''}${(plpc * 100).toFixed(2)}%)`
                : '';
            const label = `POS ${side} ${qtyText} @ ${entry.toFixed(2)}${plText}`;
            ctx.font = 'bold 12px Arial';
            let labelY = Math.max(margin + 12, Math.min(height - margin - 2, posY - 5));
            while (rightLabelYs.some(y => Math.abs(y - labelY) < 14)) {
                labelY -= 14;
            }
            rightLabelYs.push(labelY);
            const labelW = ctx.measureText(label).width;
            ctx.fillStyle = '#00d1ff';
            ctx.fillText(label, width - margin - labelW - 6, labelY);
        });
    }

    // Draw trade groups
    tradeGroups = {};

    if (window.current_trend) {
        let trend = window.current_trend

        // ------------- Range Lines

        const start_inv_Y = height - margin - ((trend.start.inv - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        ctx.beginPath();
        ctx.moveTo(margin, start_inv_Y);
        ctx.lineTo(width - margin, start_inv_Y);
        ctx.setLineDash([5, 5]);
        ctx.strokeStyle = 'white';
        ctx.stroke();
        ctx.setLineDash([]);
        //
        const end_inv_Y = height - margin - ((trend.end.inv - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        ctx.beginPath();
        ctx.moveTo(margin, end_inv_Y);
        ctx.lineTo(width - margin, end_inv_Y);
        ctx.setLineDash([5, 5]);
        ctx.strokeStyle = 'white';
        ctx.stroke();
        ctx.setLineDash([]);

        // ------------- Range Boxes
        
        const getY = (price) => height - margin - ((price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);

        // --- Draw Start Box ---
        const startPointY = getY(trend.start.point);
        const startTrendStartY = getY(trend.start.trendStart);
        const startBoxY = Math.min(startPointY, startTrendStartY);
        const startBoxHeight = Math.abs(startPointY - startTrendStartY);

        // Set the color for the start box (e.g., semi-transparent green)
        ctx.fillStyle = 'rgba(0, 255, 0, 0.2)';
        ctx.fillRect(margin, startBoxY, width - 2 * margin, startBoxHeight);

        // --- Draw End Box ---
        const endPointY = getY(trend.end.point);
        const endTrendStartY = getY(trend.end.trendStart);
        const endBoxY = Math.min(endPointY, endTrendStartY);
        const endBoxHeight = Math.abs(endPointY - endTrendStartY);

        // Set the color for the end box (e.g., semi-transparent red)
        ctx.fillStyle = 'rgba(255, 0, 0, 0.2)';
        ctx.fillRect(margin, endBoxY, width - 2 * margin, endBoxHeight);

        if (window.trend_state_toggle !== false) {
            if (trend.l2h && trend.l2h.point != null) {
                const l2hY = height - margin - ((trend.l2h.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
                ctx.beginPath();
                ctx.moveTo(margin, l2hY);
                ctx.lineTo(width - margin, l2hY);
                ctx.strokeStyle = '#ffffff';
                ctx.stroke();
                ctx.fillStyle = '#ffffff';
                ctx.font = '12px Arial';
                ctx.textBaseline = 'bottom';
                ctx.fillText('L2H ' + trend.l2h.point, width - 100, l2hY - 5);
            }

            if (trend.l2g && trend.l2g.point != null) {
                const l2gY = height - margin - ((trend.l2g.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
                ctx.beginPath();
                ctx.moveTo(margin, l2gY);
                ctx.lineTo(width - margin, l2gY);
                ctx.strokeStyle = '#ffffff';
                ctx.stroke();
                ctx.fillStyle = '#ffffff';
                ctx.font = '12px Arial';
                ctx.textBaseline = 'bottom';
                ctx.fillText('L2G ' + trend.l2g.point, width - 100, l2gY - 5);
            }
        }


        function priceY(price, height, margin, minPrice, maxPrice) {
            return height - margin - ((price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        }


        const slotWrites = Array.isArray(trend.slotWrites) ? trend.slotWrites : [];
        for (let i = 0; i < slotWrites.length; i++) {
            const w = slotWrites[i];
            if (!w.block || !w.trendStart || !w.old || !w.old.point) continue;
            const y1 = priceY(w.old.point, height, margin, minPrice, maxPrice);
            const y2 = priceY(w.trendStart, height, margin, minPrice, maxPrice);
            ctx.fillStyle = w.kind === 'reversal' ? 'rgba(255, 80, 80, 0.15)' : 'rgba(80, 180, 255, 0.15)';
            ctx.fillRect(margin, Math.min(y1, y2), width - 2 * margin, Math.abs(y1 - y2));
        }

        const setups = Array.isArray(trend.setups) ? trend.setups : [];
        for (let i = 0; i < setups.length; i++) {
            const s = setups[i];
            if (s.status !== 'potential') continue;
            const entryY = priceY(s.entryPrice, height, margin, minPrice, maxPrice);
            const stopY = priceY(s.stopPrice, height, margin, minPrice, maxPrice);
            ctx.setLineDash([4, 4]);
            ctx.strokeStyle = s.side === 'long' ? '#3dd68c' : '#ff7a7a';
            ctx.beginPath();
            ctx.moveTo(margin, entryY);
            ctx.lineTo(width - margin, entryY);
            ctx.stroke();
            ctx.strokeStyle = '#ff5c5c';
            ctx.beginPath();
            ctx.moveTo(margin, stopY);
            ctx.lineTo(width - margin, stopY);
            ctx.stroke();
            ctx.setLineDash([]);
            const targets = Array.isArray(s.profitTargets) ? s.profitTargets : [];
            for (let t = 0; t < targets.length; t++) {
                const y = priceY(targets[t], height, margin, minPrice, maxPrice);
                ctx.fillStyle = '#d6c15a';
                ctx.fillText('T' + (t + 1) + ' ' + targets[t], width - 120, y - 2);
            }
            ctx.fillStyle = '#ffffff';
            ctx.fillText(s.side + ' ' + s.reason, margin + 8, entryY - 4);
        }

        window.loadPotentialSetup = function (setup) {
            if (!setup || setup.status !== 'potential') return
            draw_lines = draw_lines.filter(l => !['entry', 'stop', 'pt'].includes(l.type))
            draw_lines.push({ type: 'entry', price: setup.entryPrice, color: '#3dd68c' })
            draw_lines.push({ type: 'stop', price: setup.stopPrice, color: '#ff0000', fromRR: false });
            const targets = Array.isArray(setup.profitTargets) ? setup.profitTargets : [];
            for (let i = 0; i < targets.length; i++) {
                draw_lines.push({ type: 'pt', price: targets[i], color: '#d6c15a' });
            }
            if (window.updateSidebar) window.updateSidebar()
            drawCandlestickChart(window.stockData, window.start, window.end)
        }
    }

    if (current_trades) {
        current_trades.forEach(trade => {
            if (!tradeGroups[trade.group_id]) {
                tradeGroups[trade.group_id] = [];
            }
            tradeGroups[trade.group_id].push(trade);
        });

        Object.values(tradeGroups).forEach(trades => {
            // Calculate Y positions for entry/stop/targets
            const entryY = height - margin - ((trades[0].entry_price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            const stopY = height - margin - ((trades[0].stop_price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            const ptYs = trades.map(trade =>
                height - margin - ((trade.pt_price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin)
            );

            // Draw entry line
            ctx.beginPath();
            ctx.moveTo(margin, entryY);
            ctx.lineTo(width - margin, entryY);
            ctx.strokeStyle = trades[0].entry_status === 'FILLED' ? 'rgba(0, 255, 0, 0.8)' : 'rgba(0, 255, 0, 0.5)';
            ctx.stroke();

            // Draw stop loss line
            ctx.beginPath();
            ctx.moveTo(margin, stopY);
            ctx.lineTo(width - margin, stopY);
            ctx.strokeStyle = trades[0].stop_status === 'FILLED' ? 'rgba(255, 0, 0, 0.8)' : 'rgba(255, 0, 0, 0.5)';
            ctx.stroke();

            // Draw profit target lines
            trades.forEach((trade, i) => {
                const ptY = ptYs[i];
                ctx.beginPath();
                ctx.moveTo(margin, ptY);
                ctx.lineTo(width - margin, ptY);
                ctx.strokeStyle = trade.pt_status === 'FILLED' ? 'rgba(255, 255, 0, 0.8)' : 'rgba(255, 255, 0, 0.5)';
                ctx.stroke();
            });

            // Draw connecting lines between targets
            ctx.beginPath();
            ctx.setLineDash([5, 5]);
            ctx.strokeStyle = 'rgba(255, 255, 255, 0.3)';
            ptYs.forEach((ptY, i) => {
                if (i > 0) {
                    ctx.moveTo(margin, ptYs[i - 1]);
                    ctx.lineTo(width - margin, ptY);
                }
            });
            ctx.stroke();
            ctx.setLineDash([]);

            // Draw R:R ratios
            trades.forEach((trade, i) => {
                const ptY = ptYs[i];
                const riskAmount = Math.abs(trade.entry_price - trade.stop_price);
                const rewardAmount = Math.abs(trade.pt_price - trade.entry_price);
                const rrRatio = (rewardAmount / riskAmount).toFixed(2);

                ctx.fillStyle = 'white';
                ctx.font = '12px Arial';
                ctx.fillText(`R:R ${rrRatio}`, width - 80, ptY - 5);
            });
        });
    }

    // Draw triggers
    // console.log("Current_Triggers: ", window.current_triggers.length)
    if (window.current_triggers) {
        // console.log("There are Current Triggers available")
        window.current_triggers.forEach(trigger => {
            // console.log("Trigger:", trigger)
            // Skip triggered triggers
            // console.log("WINDOW TRIGGERS", window.exchange.Triggers)
            const fired = trigger.status === 'triggered';
            const triggerY = height - margin - ((trigger.price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            ctx.beginPath();
            ctx.moveTo(margin, triggerY);
            ctx.lineTo(width - margin, triggerY);
            ctx.setLineDash([5, 5]);
            ctx.strokeStyle = fired ? '#26a69a' : '#b87100';
            ctx.stroke();
            ctx.setLineDash([]);

            ctx.fillStyle = fired ? '#26a69a' : 'white';
            ctx.font = '12px Arial';
            const triggerType = trigger.type
            const label = fired ? `triggered ${triggerType}: ${trigger.price.toFixed(8)}` : `${triggerType}: ${trigger.price.toFixed(8)}`;
            ctx.fillText(label, width - 220, triggerY - 5);
        });
    }

    // Draw trends and metatrends
    if (chartState.trendlines && window.meta_trends_toggle) {
        // console.log("chart trends", chartState.trendlines)
        trendlinePoints = []; // Reset points array each redraw
        subtrendPoints = [];

        chartState.trendlines.forEach((trendline, index) => {
            if (!trendBranchVisible(trendline, firstCandleTime, lastCandleTime)) {
                return;
            }

            // Draw main trendline
            const startX = xFromTimestamp(trendline.start.time, width, margin, start, end);
            const endX = xFromTimestamp(trendline.end.time, width, margin, start, end);
            const startY = height - margin - ((trendline.start.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            const endY = height - margin - ((trendline.end.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);

            ctx.beginPath();
            ctx.moveTo(startX, startY);
            ctx.lineTo(endX, endY);
            ctx.strokeStyle = trendline.end?.color || trendline.color || '#c8c8c8';
            // ctx.strokeStyle = trendline.status === "done" ? trendline.color : trendline.color;
            ctx.lineWidth = 2;
            ctx.stroke();

            drawTrendSwingDots(ctx, trendline, index, width, height, margin, minPrice, maxPrice, start, end);
        });
    }

    if (basetrends && window.base_trends_toggle) {

        // console.log("DX_Trendlines: ", dxtrendlines)

        trendlinePoints = []; // Reset points array each redraw
        basetrends.forEach((trendline, index) => {
            if (trendFullyOutside(trendline.start?.time, trendline.end?.time, firstCandleTime, lastCandleTime)) {
                return;
            }
            const startX = xFromTimestamp(trendline.start.time, width, margin, start, end);
            const endX = xFromTimestamp(trendline.end.time, width, margin, start, end);
            const startY = height - margin - ((trendline.start.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            const endY = height - margin - ((trendline.end.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            // console.log("Trendline", trendline)

            // Draw trendline
            ctx.beginPath();
            ctx.moveTo(startX, startY);
            ctx.lineTo(endX, endY);
            // ctx.strokeStyle = trendline.status == "done" ? "gray" : "gold";
            ctx.strokeStyle = trendline.color
            // ctx.strokeStyle = trendline.status == "done" ? (trendline.direction == "up" ? "green" : "red") : "gold";
            ctx.lineWidth = 1;
            ctx.stroke();

            drawTrendSwingDots(ctx, trendline, index, width, height, margin, minPrice, maxPrice, start, end);
        });

        let last_trend = basetrends[basetrends.length - 1]
        // console.log("Last Trendline", last_trend)
    }

    // if (window.meta_trends_toggle) {
    //     const drawCurrentTrends = (nodes) => {
    //         (nodes || []).forEach(trend => {
    //             if (
    //                 trend.status === 'current' &&
    //                 trend.start &&
    //                 trend.end &&
    //                 !trendFullyOutside(
    //                     trend.start.time,
    //                     trend.end.time,
    //                     firstCandleTime,
    //                     lastCandleTime
    //                 )
    //             ) {
    //                 const startX = xFromTimestamp(trend.start.time, width, margin, start, end);
    //                 const endX = xFromTimestamp(trend.end.time, width, margin, start, end);
    //                 const startY = height - margin - ((trend.start.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
    //                 const endY = height - margin - ((trend.end.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
    //
    //                 ctx.beginPath();
    //                 ctx.moveTo(startX, startY);
    //                 ctx.lineTo(endX, endY);
    //                 ctx.strokeStyle = 'white';
    //                 ctx.lineWidth = 1;
    //                 ctx.stroke();
    //
    //                 drawTrendSwingDots(
    //                     ctx,
    //                     trend,
    //                     0,
    //                     width,
    //                     height,
    //                     margin,
    //                     minPrice,
    //                     maxPrice,
    //                     start,
    //                     end
    //                 );
    //             }
    //
    //             // drawCurrentTrends(trend.trends);
    //         });
    //     };
    //
    //     // drawCurrentTrends(chartState.trendlines || window.trendlines || []);
    // }

    const pinned = window.pinnedTrends || [];
    pinned.forEach(trend => {
        drawTrendChildren(
            ctx,
            trend,
            width,
            height,
            margin,
            minPrice,
            maxPrice,
            {
                stroke: trend.end?.color || trend.color,
                width: 2
            },
            start,
            end,
            firstCandleTime,
            lastCandleTime
        );
        drawM2s(ctx, trend, width, height, margin, minPrice, maxPrice, start, end);
    });

    const hovered = window.hoveredTrendline;
    const hoveredPinned = hovered && pinned.some(p => sameTrend(p, hovered));
    if (hovered && !hoveredPinned) {
        if (hovered.trends?.length) {
            drawTrendChildren(
                ctx,
                hovered,
                width,
                height,
                margin,
                minPrice,
                maxPrice,
                {
                    stroke: hovered.end?.color || hovered.color,
                    width: 1.5
                },
                start,
                end,
                firstCandleTime,
                lastCandleTime
            );
        }
        drawM2s(ctx, hovered, width, height, margin, minPrice, maxPrice, start, end);
    }


    if (window.trend_state_toggle !== false) {
        const levelTrends = (chartState.trendlines && window.meta_trends_toggle) ? chartState.trendlines : (window.trendlines || []);
        levelTrends.forEach(trend => {
            if (!trend?.start || !trend?.end) return;
            drawLiveSlots(ctx, trend, width, height, margin, minPrice, maxPrice);
            drawLevelStack(ctx, trend, width, height, margin, minPrice, maxPrice, start, end);
        });
    }
    drawToolbar(ctx, width, height, margin, minPrice, maxPrice);
    drawMeasures(ctx, width, height, margin, minPrice, maxPrice);
    drawCrosshair(ctx, width, height, margin, minPrice, maxPrice);

    return { ctx, width, height, margin, minPrice, maxPrice };
}

function drawM2s(ctx, trend, width, height, margin, minPrice, maxPrice, viewStart, viewEnd) {
    (trend.m2s || []).forEach(m2 => {
        const pts = [m2.prev, m2.swing, m2.extreme].filter(p => p && p.time != null && p.point != null);
        if (pts.length < 2) return;
        const color = m2.kind === 'm2l' ? '#ff6b6b' : '#4dabf7';
        ctx.save();
        ctx.beginPath();
        pts.forEach((p, i) => {
            const x = xFromTimestamp(p.time, width, margin, viewStart, viewEnd);
            const y = height - margin - ((p.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            if (i === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
        });
        ctx.strokeStyle = color;
        ctx.lineWidth = 2.5;
        ctx.stroke();
        const last = pts[pts.length - 1];
        ctx.fillStyle = color;
        ctx.font = '11px Arial';
        ctx.fillText(String(m2.kind || '').toUpperCase(), xFromTimestamp(last.time, width, margin, viewStart, viewEnd) + 6, height - margin - ((last.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin) - 4);
        ctx.restore();
    });
}

function plotY(price, height, margin, minPrice, maxPrice) {
    const y = height - margin - ((price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
    if (y < margin) return { y: margin, off: 'above' };
    if (y > height - margin) return { y: height - margin, off: 'below' };
    return { y, off: '' };
}

function drawLiveSlots(ctx, trend, width, height, margin, minPrice, maxPrice) {
    const line = (slot, label) => {
        if (!slot || slot.point == null || slot.point === 0) return;
        const placed = plotY(slot.point, height, margin, minPrice, maxPrice);
        ctx.beginPath();
        ctx.moveTo(margin, placed.y);
        ctx.lineTo(width - margin, placed.y);
        ctx.strokeStyle = '#ffffff';
        ctx.lineWidth = 1;
        ctx.stroke();
        ctx.fillStyle = '#ffffff';
        ctx.font = '12px Arial';
        ctx.textBaseline = placed.off === 'above' ? 'top' : 'bottom';
        const suffix = placed.off ? ' ' + placed.off : '';
        ctx.fillText(label + ' ' + slot.point + suffix, width - 140, placed.off === 'above' ? placed.y + 2 : placed.y - 3);
    };
    line(trend.l2h, 'L2H');
    line(trend.l2g, 'L2G');
}

function drawLevelStack(ctx, trend, width, height, margin, minPrice, maxPrice, viewStart, viewEnd) {
    const stack = Array.isArray(trend.stack) ? trend.stack : [];
    for (let i = 0; i < stack.length; i++) {
        const mark = stack[i];
        const n = mark.n || (i + 1);
        const gained = mark.outcome === 'gained';
        drawMarkedLevel(ctx, mark, n + ' ' + (gained ? 'GAIN' : 'LOST'), gained ? '#3dd68c' : '#ff5c5c', width, height, margin, minPrice, maxPrice, viewStart, viewEnd);
    }
}

function drawMarkedLevel(ctx, mark, label, color, width, height, margin, minPrice, maxPrice, viewStart, viewEnd) {
    if (!mark || mark.price == null) return;
    const placed = plotY(mark.price, height, margin, minPrice, maxPrice);
    const y = placed.y;
    let x = mark.time != null
        ? xFromTimestamp(mark.time, width, margin, viewStart, viewEnd)
        : margin + 8;
    x = Math.max(margin + 4, Math.min(width - margin - 8, x));
    ctx.save();
    ctx.beginPath();
    ctx.moveTo(margin, y);
    ctx.lineTo(width - margin, y);
    ctx.strokeStyle = color;
    ctx.globalAlpha = 0.35;
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.globalAlpha = 1;
    ctx.beginPath();
    ctx.arc(x, y, 4, 0, 2 * Math.PI);
    ctx.fillStyle = color;
    ctx.fill();
    ctx.font = '12px Arial';
    ctx.textBaseline = placed.off === 'above' ? 'top' : 'bottom';
    const state = mark.reaction === 'rejected' || mark.reaction === 'regained' ? mark.reaction : 'untested';
    const off = placed.off ? ' ' + placed.off : '';
    const textY = placed.off === 'above' ? y + 2 : y - 4;
    ctx.fillText(label + ' ' + state + ' ' + mark.price + off, x + 6, textY);
    ctx.restore();
}
function drawTrendChildren(ctx, trend, width, height, margin, minPrice, maxPrice, style, viewStart, viewEnd, firstTs, lastTs) {
    if (!trend?.trends?.length) return;
    let kids = trend.trends;
    while (kids.length === 1 && kids[0] &&
        kids[0].start?.time === trend.start?.time &&
        kids[0].end?.time === trend.end?.time &&
        kids[0].start?.point === trend.start?.point &&
        kids[0].end?.point === trend.end?.point &&
        kids[0].trends?.length) {
        kids = kids[0].trends;
    }
    ctx.save();
    ctx.strokeStyle = style.stroke;
    ctx.lineWidth = style.width;
    kids.forEach(subtrend => {
        if (trendFullyOutside(subtrend.start?.time, subtrend.end?.time, firstTs, lastTs)) return;
        const startX = xFromTimestamp(subtrend.start.time, width, margin, viewStart, viewEnd);
        const endX = xFromTimestamp(subtrend.end.time, width, margin, viewStart, viewEnd);
        const startY = height - margin - ((subtrend.start.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        const endY = height - margin - ((subtrend.end.point - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
        ctx.beginPath();
        ctx.moveTo(startX, startY);
        ctx.lineTo(endX, endY);
        ctx.strokeStyle = subtrend.color || subtrend.end?.color || '#c8c8c8';
        ctx.stroke();
        drawTrendSwingDots(ctx, subtrend, 0, width, height, margin, minPrice, maxPrice, viewStart, viewEnd);
    });
    ctx.restore();
}

function drawCrosshair(ctx, width, height, margin, minPrice, maxPrice) {
    const mouseX = window.mouseX ?? 0;
    const mouseY = window.mouseY ?? 0;

    // Draw vertical line
    ctx.beginPath();
    ctx.moveTo(mouseX, margin);
    ctx.lineTo(mouseX, height - margin);
    ctx.strokeStyle = 'rgba(100,100,100,0.5)';
    ctx.stroke();

    // Draw horizontal line
    ctx.beginPath();
    ctx.moveTo(margin, mouseY);
    ctx.lineTo(width - margin, mouseY);
    ctx.strokeStyle = 'rgba(100,100,100,0.5)';
    ctx.stroke();

    // Calculate price - fixed formula to match the candlestick scaling
    price = minPrice + ((height - margin - mouseY) / (height - 2 * margin)) * (maxPrice - minPrice);
    ctx.fillStyle = 'white';
    ctx.fillText(price.toFixed(2), width - 40, mouseY - 5);
}

window.showPointMenu = function(x, y) {
    console.log("X", x)
    console.log("Y", y)
    console.log("Price", price)

    document.querySelectorAll('.chart-point-menu').forEach(el => el.remove())

    const menu = document.createElement('div')
    menu.className = 'trendline-point-menu';
    menu.style.position = 'absolute';
    menu.style.left = `${typeof x === 'number' ? x : (window.mouseX ?? 0)}px`;
    menu.style.top = `${typeof y === 'number' ? y : (window.mouseY ?? 0)}px`;
    menu.style.backgroundColor = '#333';
    menu.style.color = 'white';
    menu.style.padding = '10px';
    menu.style.border = '1px solid #666';
    menu.style.borderRadius = '4px';
    menu.style.display = 'block';
    menu.style.zIndex = '1000';
    menu.style.pointerEvents = 'auto';
    menu.style.minWidth = '150px';

    menu.innerHTML = `
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <strong>Point Menu</strong>
            <span class="close-menu" style="cursor: pointer; padding: 0 5px;">×</span>
        </div>
        <div class="line-menu-item" data-action="entry">Entry</div>
        <div class="line-menu-item" data-action="stop">Stop Loss</div>
        <div class="line-menu-item" data-action="pt">Profit Target</div>
        <div class="line-menu-item" data-action="trigger">Trigger</div>
    `;

    document.body.appendChild(menu);

    // Close menu when clicking the X button
    menu.querySelector('.close-menu').addEventListener('click', () => {
        menu.remove();
    });

    // Close menu when hovering off
    menu.addEventListener('mouseleave', () => {
        menu.remove();
    });

    menu.querySelectorAll('.line-menu-item').forEach(item => {
        item.addEventListener('click', function (ev) {
            const action = this.dataset.action;
            window.lastMenuPageX = ev.pageX;
            window.lastMenuPageY = ev.pageY;
            const line = { price: price };
            handleLineAction(action, line);
            menu.remove();
            drawCandlestickChart(window.stockData, window.start, window.end);
        });
    });

    // Close menu when clicking outside
    const closeMenuOnOutsideClick = (event) => {
        if (!menu.contains(event.target) && !event.target.classList.contains('line-menu-item')) {
            menu.remove();
            document.removeEventListener('click', closeMenuOnOutsideClick);
        }
    };
    setTimeout(() => {
        document.addEventListener('click', closeMenuOnOutsideClick);
    }, 0);
}

function measurePointXY(pt, width, height, margin, minPrice, maxPrice) {
    return {
        x: xFromBarIndex(pt.barIndex, width, margin, window.start, window.end),
        y: priceToY(pt.price, height, margin, minPrice, maxPrice)
    };
}

function drawMeasureOverlay(ctx, start, end, width, height, margin, minPrice, maxPrice, opts) {
    const p1 = measurePointXY(start, width, height, margin, minPrice, maxPrice);
    const p2 = measurePointXY(end, width, height, margin, minPrice, maxPrice);
    const stats = measureStats(start, end);
    const up = stats.delta >= 0;
    const color = up ? '#26a69a' : '#ef5350';
    const fill = up ? 'rgba(38, 166, 154, 0.12)' : 'rgba(239, 83, 80, 0.12)';
    const x = Math.min(p1.x, p2.x);
    const y = Math.min(p1.y, p2.y);
    const w = Math.abs(p2.x - p1.x);
    const h = Math.abs(p2.y - p1.y);

    ctx.save();
    ctx.fillStyle = fill;
    ctx.fillRect(x, y, w, h);
    ctx.strokeStyle = color;
    ctx.lineWidth = opts.preview ? 1 : 1.5;
    ctx.setLineDash(opts.preview ? [5, 4] : []);
    ctx.strokeRect(x, y, w, h);
    ctx.beginPath();
    ctx.moveTo(p1.x, p1.y);
    ctx.lineTo(p2.x, p2.y);
    ctx.stroke();
    ctx.setLineDash([]);

    const sign = stats.delta >= 0 ? '+' : '';
    const lines = [
        `${sign}${stats.pct.toFixed(2)}%`,
        `${sign}${formatMeasurePrice(stats.delta)}`,
        `${stats.bars} bar${stats.bars === 1 ? '' : 's'}`
    ];
    const padX = 8;
    const padY = 6;
    const lineH = 14;
    const boxW = 92;
    const boxH = padY * 2 + lineH * lines.length + (opts.showClose ? 2 : 0);
    let labelX = (p1.x + p2.x) / 2 - boxW / 2;
    let labelY = (p1.y + p2.y) / 2 - boxH / 2;
    labelX = Math.max(margin, Math.min(labelX, width - margin - boxW));
    labelY = Math.max(margin, Math.min(labelY, height - margin - boxH));

    ctx.fillStyle = 'rgba(20, 25, 40, 0.92)';
    ctx.strokeStyle = color;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.rect(labelX, labelY, boxW, boxH);
    ctx.fill();
    ctx.stroke();

    ctx.font = 'bold 12px Arial';
    ctx.fillStyle = color;
    ctx.fillText(lines[0], labelX + padX, labelY + padY + 11);
    ctx.font = '11px Arial';
    ctx.fillStyle = '#e0e0e0';
    ctx.fillText(lines[1], labelX + padX, labelY + padY + 11 + lineH);
    ctx.fillText(lines[2], labelX + padX, labelY + padY + 11 + lineH * 2);

    if (opts.showClose) {
        const closeSize = 12;
        const closeX = labelX + boxW - closeSize - 4;
        const closeY = labelY + 4;
        const hovered = window.hoveredMeasureId === opts.id;
        ctx.fillStyle = hovered ? '#ff6666' : '#888';
        ctx.font = 'bold 12px Arial';
        ctx.fillText('✕', closeX, closeY + 10);
        window.measureHitAreas.push({
            id: opts.id,
            x: closeX - 2,
            y: closeY - 2,
            w: closeSize + 4,
            h: closeSize + 4
        });
    }
    ctx.restore();
}

function drawMeasures(ctx, width, height, margin, minPrice, maxPrice) {
    window.measureHitAreas = [];
    const committed = window.measures || [];
    committed.forEach(m => {
        if (!m?.start || !m?.end) return;
        drawMeasureOverlay(ctx, m.start, m.end, width, height, margin, minPrice, maxPrice, {
            id: m.id,
            showClose: true,
            preview: false
        });
    });

    const draft = window.measureDraft;
    if (draft?.start) {
        const end = draft.end || pointFromMouse(window.mouseX, window.mouseY, window.chartState);
        if (end) {
            drawMeasureOverlay(ctx, draft.start, end, width, height, margin, minPrice, maxPrice, {
                preview: true,
                showClose: false
            });
        }
    }
}

function drawToolbar(ctx, width, height, margin, minPrice, maxPrice) {
    let activeLineIndex = -1;
    const entryLine = draw_lines.find(l => l.type === 'entry');
    const stopLine = draw_lines.find(l => l.type === 'stop');
    const firstPt = draw_lines.find(l => l.type === 'pt')
    
    if (entryLine && firstPt && typeof window.getIdealStopPrice === 'function') {
        const ratio = window.rr || 4;
        const ideal = window.getIdealStopPrice(entryLine.price, firstPt.price, ratio);
        if (ideal != null && isFinite(ideal)) {
            const y = height - margin - ((ideal - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);
            ctx.save();
            ctx.setLineDash([6, 4]);
            ctx.strokeStyle = '#ff9800';
            ctx.lineWidth = 1.5;
            ctx.beginPath();
            ctx.moveTo(margin, y);
            ctx.lineTo(width - margin, y);
            ctx.stroke();
            ctx.setLineDash([]);
            ctx.fillStyle = '#ff9800';
            ctx.font = '12px Arial';
            ctx.fillText(`R:R stop ${ratio}R @ ${ideal.toFixed(ideal < 1 ? 8 : 2)}`, width - 200, y - 5);
            ctx.restore();
        }
    }

    draw_lines.forEach((line, index) => {
        // Convert price back to Y coordinate
        const y = height - margin - ((line.price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);

        if (line.type === 'trigger') {
            ctx.setLineDash([5, 5])
        } else {
            ctx.setLineDash([])
        }

        ctx.beginPath();
        ctx.moveTo(margin, y);
        ctx.lineTo(width - margin, y);
        ctx.strokeStyle = line.color || 'yellow';
        ctx.stroke();

        ctx.fillStyle = 'white';
        ctx.font = '12px Arial';
        if (line.type === 'trigger') {
            const lastCandle = stockData[stockData.length - 1]
            const currentPrice = lastCandle.Close
            const triggerType = line.price > currentPrice ? 'Trigger Above' : 'Trigger Below'
            ctx.fillText(`${triggerType}: ${line.price.toFixed(8)}`, width - 200, y - 5)
        } else if (line.type === 'pt' && entryLine && stopLine && typeof calculateRR === 'function') {
            const rrRatio = calculateRR(entryLine.price, stopLine.price, line.price);
            ctx.fillText(`pt - ${line.price.toFixed(2)}  R:R ${rrRatio}`, width - 160, y - 5);
        } else {
            ctx.fillText(`${line.type ? line.type + ' - ' : ''}${line.price.toFixed(2)}`, width - 120, y - 5);
        }
    });

    drawBracketBoxes(ctx, width, height, margin, minPrice, maxPrice);

}

// Draw filled boxes + draggable handles
window.drawBracketBoxes = function(ctx, width, height, margin, minPrice, maxPrice) {
    const brackets = {};

    draw_lines.forEach(line => {
        if (!line.isBracket || !line.bracketId) return;
        if (!brackets[line.bracketId]) brackets[line.bracketId] = {};
        brackets[line.bracketId][line.type] = line;
    });

    Object.values(brackets).forEach(b => {
        const entryLine = b.entry;
        const stopLine = b.stop;
        const tpLine = b.pt;

        if (!entryLine || !stopLine || !tpLine) return;

        const getY = (price) => height - margin - ((price - minPrice) / (maxPrice - minPrice)) * (height - 2 * margin);

        const entryY = getY(entryLine.price);
        const stopY = getY(stopLine.price);
        const tpY = getY(tpLine.price);

        // Green box: Entry → TP
        ctx.fillStyle = 'rgba(0, 255, 0, 0.12)';
        ctx.fillRect(margin, Math.min(entryY, tpY), width - 2 * margin, Math.abs(entryY - tpY));

        // Red box: Entry → Stop
        ctx.fillStyle = 'rgba(255, 0, 0, 0.12)';
        ctx.fillRect(margin, Math.min(entryY, stopY), width - 2 * margin, Math.abs(entryY - stopY));

        // Horizontal lines
        ctx.lineWidth = 2;
        ctx.beginPath(); ctx.moveTo(margin, entryY); ctx.lineTo(width - margin, entryY); ctx.strokeStyle = '#00ff88'; ctx.stroke();
        ctx.beginPath(); ctx.moveTo(margin, stopY);  ctx.lineTo(width - margin, stopY);  ctx.strokeStyle = '#ff4444'; ctx.stroke();
        ctx.beginPath(); ctx.moveTo(margin, tpY);    ctx.lineTo(width - margin, tpY);    ctx.strokeStyle = '#ffff00'; ctx.stroke();

        // Draggable handles (circles)
        const drawHandle = (y, color, isHovered = false) => {
            ctx.beginPath();
            ctx.arc(width - margin - 20, y, isHovered ? 7 : 5, 0, Math.PI * 2);
            ctx.fillStyle = color;
            ctx.fill();
            ctx.strokeStyle = '#ffffff';
            ctx.lineWidth = 1.5;
            ctx.stroke();
        };

        drawHandle(entryY, '#00ff88', window.hoveredBracketPoint?.type === 'entry');
        drawHandle(stopY,  '#ff4444', window.hoveredBracketPoint?.type === 'stop');
        drawHandle(tpY,    '#ffff00', window.hoveredBracketPoint?.type === 'pt');
    });
};



