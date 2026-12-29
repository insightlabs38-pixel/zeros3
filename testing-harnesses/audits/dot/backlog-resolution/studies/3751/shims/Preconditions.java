package org.apache.iceberg.relocated.com.google.common.base;
public final class Preconditions {
 public static void checkArgument(boolean ok,String msg,Object... args){if(!ok)throw new IllegalArgumentException(String.format(msg,args));}
 public static void checkState(boolean ok,String msg,Object... args){if(!ok)throw new IllegalStateException(String.format(msg,args));}
}
