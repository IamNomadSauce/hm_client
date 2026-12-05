
[] Trendlines
    - [x] Show M2L/M2H
    - [] Step through trendline levels
    - [] Dynamic l2h/l2g updates
        - [] Need to add a range block between l2g/l2h and the trend start of the trendline that gained/lost the level
        - [] add to stack Stack -> update stack of trendlines with trendstate
            - trend (thoughts):
                - m2l = previous low + lh (swing) + new low
                - m2h = previous high + hl (swing) + new high
                - made of subtrends
                    - first trend = trend start
                        - Occurs after m2l is gained
                    - last trend = trend stop
                        - Occurs after m2g is lost
                - (trend states): direction (up/down) - 
                - (level states): Gained - Lost - Tested
                - If l2h/l2g = gained/lost -> tested?
                - continuation and reversal:
                    - continue to gain highs and test them continuing the trend
                    - rejecting the m2l/m2h
                - f(m2l/m2h) = ((m2l & gained & tested (confirmed = bounce off m2l )) || (m2h & lost & tested (confirmed = reject m2h)))->target stack of untested levels from most recent all the way to trend start
                - (enter trade (long/short) where bounce/rejects)

|a\b| HH | LL | HL | LH |
|-|-|-| -| -|


|Bit|1|0|
|-|-|-|
|D|up|down|
|C|	last close was a gain (above)|	last close was a failure (below)|
|T|	price has returned since that close|	not yet|
|R|	return closed above (bounce)|	return closed below (reject)|
|H|	a close exists|	open|
|Tc|	this candle trades the level|	no touch|
|F|	gap through the other side (beyond-close, no touch)|	not a gap flip|

{D, C, T, R, H, Tc, F}

Z = 1 means gained, 0 means lost. X means do not write a result.

|DC\TR|00|01|11|10|
|-|-|-|-|-|
|00|x|x|1|0|
|01|x|x|1|0|
|11|x|x|1|0|
|10|x|x|1|0|
The four 1s are the tested-bounce column. The four 0s are the tested-reject column. Direction and prior close do not change the label.

Long:

|DC\TR|00|01|11|10|
|-|-|-|-|-|
|00|0|0|0|0|
|01|0|0|0|0|
|11|0|0|1|0|
|10|0|0|0|0|


Short:

|DC\TR|00|01|11|10|
|-|-|-|-|-|
|00|0|0|0|1|
|01|0|0|0|0|
|11|0|0|0|0|
|10|0|0|0|0|


C' = close bit after this candle
XuXd = Close above, close below

|C'\XuXd|00|01|11|10|
|-|-|-|-|-|
|0|0|0|x|1|
|1|1|0|x|1|
C' = Xu + C * Xd'

T' is tested after this candle

|HT\TcF|00|01|11|10| - |
|-|-|-|-|-|-|
|00|0|0|x|0| Open |
|01|x|x|x|x| tested with no close|
|11|1|0|x|1| already tested|
|10|0|0|x|1| closed, not yet tested|

T' = F' * (H * Tc + T * Tc')

-----
Carried State: (D, L2H, L2G)

W = Rewrite bit.

|DG\AB|HL-00|LL-01|HH-11|LH-10|
|-|-|-|-|-|
|down G=0 00|0|0|1|0|
|Down G=1 01|0|1|1|0|
|Up G=1 11|0|1|1|0|
|up G=0 10|0|1|0|0|
W = B * (G + (D xor A))


D'
|DG\AB|HL-00|LL-01|HH-11|LH-10|
|-|-|-|-|-|
|down G=0 00|0|0|1|0|
|Down G=1 01|0|0|1|0|
|Up G=1 11|1|0|1|1|
|up G=0 10|1|0|1|1|
D' = D xor (B * (D xor A))

L2H/L2G
K=Keep, 
E=Swing's End, 
S=Swing's Start, 
P=Segment's currend end. 
|DG\AB|HL-00|LL-01|HH-11|LH-10|
|-|-|-|-|-|
|down G=0 00|K/K|K/K|P/E|K/K|
|Down G=1 01|K/K|E/S|P/E|K/K|
|Up G=1 11|K/K|E/P|S/E|K/K|
|up G=0 10|K/K|E/P|K/K|K/K|


----------
TODOS

[x] level stacks on chart.
[] Hide trade bar
[] fix dxtrendlines
    - 

[] Test trade creation/execution
[x] add asset from available products on exchange
[x] fix pan and zoom to be more like tradingview's chart
[x] add risk:reward ratio for the trade bracket tool and make the vertical boundrie resizeable
[x] make lines from line tool persist between reloads
[X] replace old trade setup sidebar -> make sleek/slim top bar that shows trade struction and conditional execution
  - [X] fix adding third pt
  - [x] adding triggers to the trade setup
  	- [x] line tool
  	- [x] trigger tool
[x] Fix trigger creation edit/delete issue
[x] Fix issue with trigger being added 
[x] fix alpaca candle retrieval issues
