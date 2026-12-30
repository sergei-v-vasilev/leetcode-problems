package algorithms.binarysearch;

import java.util.TreeMap;

/**
 * 731. My Calendar II
 */
public class MyCalendarTwo {

    private TreeMap<Integer, Integer> intervals;

    public MyCalendarTwo() {
        this.intervals = new TreeMap<>();
    }

    public boolean book(int startTime, int endTime) {
        if (!isPossibleToBook(startTime, endTime)) {
            return false;
        }

        var tailMap = intervals.tailMap(startTime);
        for (var entry : tailMap.entrySet()) {
            var time = entry.getKey();
            if (endTime <= time) {
                break;
            }
            var counter = entry.getValue();
            tailMap.put(time, counter + 1);
        }
        addToIntervals(startTime, 1);
        addToIntervals(endTime, -1);
        return true;
    }

    private boolean isPossibleToBook(int startTime, int endTime) {
        if (intervals.containsKey(startTime)) {
            if (intervals.get(startTime) + 1 > 2) {
                return false;
            }
        } else {
            var headMap = intervals.headMap(startTime);
            if (!headMap.isEmpty() && headMap.get(headMap.lastKey()) + 1 > 2) {
                return false;
            }
        }
        var tailMap = intervals.tailMap(startTime);
        for (var entry : tailMap.entrySet()) {
            var time = entry.getKey();
            if (endTime <= time) {
                return true;
            }
            if (entry.getValue() + 1 > 2) {
                return false;
            }
        }
        return true;
    }

    private void addToIntervals(int time, int increment) {
        if (!intervals.containsKey(time)) {
            var headMap = intervals.headMap(time);
            var counter = 1;
            if (!headMap.isEmpty()) { //for endTime cannot be empty
                counter = headMap.get(headMap.lastKey()) + increment;
            }
            intervals.put(time, counter);
        }
    }
}
