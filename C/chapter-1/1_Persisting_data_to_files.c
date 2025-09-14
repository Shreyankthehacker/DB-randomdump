#include<stdio.h>
#include<stdlib.h>
#include<unistd.h> // write and close 
#include<fcntl.h> // for open
#include<errno.h>// for strerror
#include<string.h>
#include<sys/stat.h>

int SaveData1(const char *path , const unsigned char *data , size_t len){
    int fd = open(path , O_WRONLY | O_CREAT | O_TRUNC,0664) ; // 0664 for unix permissin and these flags are write only ccreate if not exist and if exists truncate it and set size to 0 bytes
    if(fd==-1)return errno;
    printf("%d",fd);
    size_t written = write(fd,data,len);
    close(fd);
    if(written==-1|| (size_t)written!=len) return errno;
    return 0;
    
}

int main (){
    const char *filename = "output.txt";
    const char *text  = "Hello savedata";
    int err = SaveData1(filename,text,strlen(text));
    if(err!=0){
        fprintf(stderr,"savedata failed %s",strerror(err));
        return 0;
    }
    printf("File saved successfully");
    return 1;
}