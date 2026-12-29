package org.apache.iceberg.util;
import java.util.ArrayList;import java.util.List;
public final class ArrayUtil {public static List<Integer> toIntList(int[] a){var x=new ArrayList<Integer>(a.length);for(int n:a)x.add(n);return x;}}
